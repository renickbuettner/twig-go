//! C ABI over `twig-rs`. The Go package (`twig`) calls these functions through cgo.
//!
//! Conventions
//! - Every function returns `0` on success and a non-zero code on failure.
//! - Strings go in as NUL-terminated UTF-8 and come out as heap strings owned by this library;
//!   release them with [`twig_string_free`].
//! - Failures are reported as a JSON object in `*err`
//!   (`kind`, `message`, `raw_message`, `template_name`, `line`, `column`, `missing_template`).
//! - Panics never cross the boundary; they become an error with kind `"panic"`.
#![allow(clippy::missing_safety_doc)]

use std::ffi::{CStr, CString, c_char, c_int};
use std::panic::{AssertUnwindSafe, catch_unwind};
use std::ptr;
use std::sync::Arc;

use serde_json::{Map, Value as Json, json};
use twig_rs::env::Autoescape;
use twig_rs::loader::ArrayLoader;
use twig_rs::{Array, Environment, Error, ErrorKind, Key, Value};

/// An engine plus, in in-memory mode, a handle to its template store.
pub struct TwigEngine {
    env: Environment,
    memory: Option<Arc<ArrayLoader>>,
}

const OK: c_int = 0;
const ERR: c_int = 1;

fn kind_name(kind: ErrorKind) -> &'static str {
    match kind {
        ErrorKind::Syntax => "syntax",
        ErrorKind::Runtime => "runtime",
        ErrorKind::Loader => "loader",
        ErrorKind::Security => "security",
        ErrorKind::NotImplemented => "unsupported",
    }
}

fn missing_template(raw: &str) -> Option<String> {
    raw.strip_prefix("Template \"")?
        .strip_suffix("\" is not defined.")
        .map(str::to_owned)
}

fn error_json(e: &Error) -> Json {
    let missing = (e.kind() == ErrorKind::Loader)
        .then(|| missing_template(e.raw_message()))
        .flatten();
    json!({
        "kind": kind_name(e.kind()),
        "message": e.to_string(),
        "raw_message": e.raw_message(),
        "template_name": e.template_name(),
        "line": e.template_line().filter(|l| *l > 0 && *l != usize::MAX),
        "column": e.template_column(),
        "missing_template": missing,
    })
}

fn api_error(kind: &str, message: impl Into<String>) -> Json {
    let message = message.into();
    json!({ "kind": kind, "message": message, "raw_message": message })
}

fn into_c(s: String) -> *mut c_char {
    // Interior NULs cannot be represented; replace them rather than dropping the string.
    CString::new(s.replace('\0', "\u{FFFD}"))
        .map(CString::into_raw)
        .unwrap_or(ptr::null_mut())
}

unsafe fn set_err(err: *mut *mut c_char, e: Json) {
    if !err.is_null() {
        unsafe { *err = into_c(e.to_string()) };
    }
}

unsafe fn arg<'a>(p: *const c_char, name: &str) -> Result<&'a str, Json> {
    if p.is_null() {
        return Err(api_error("api", format!("`{name}` must not be NULL")));
    }
    unsafe { CStr::from_ptr(p) }
        .to_str()
        .map_err(|_| api_error("api", format!("`{name}` is not valid UTF-8")))
}

/// Runs `f`, converting panics into an error.
unsafe fn guarded(err: *mut *mut c_char, f: impl FnOnce() -> Result<(), Json>) -> c_int {
    match catch_unwind(AssertUnwindSafe(f)) {
        Ok(Ok(())) => OK,
        Ok(Err(e)) => {
            unsafe { set_err(err, e) };
            ERR
        }
        Err(p) => {
            let msg = p
                .downcast_ref::<&str>()
                .map(|s| (*s).to_owned())
                .or_else(|| p.downcast_ref::<String>().cloned())
                .unwrap_or_else(|| "internal panic".to_owned());
            unsafe { set_err(err, api_error("panic", msg)) };
            ERR
        }
    }
}

fn to_value(j: &Json) -> Value {
    match j {
        Json::Null => Value::Null,
        Json::Bool(b) => Value::Bool(*b),
        Json::Number(n) => n
            .as_i64()
            .map(Value::Int)
            .unwrap_or_else(|| Value::Float(n.as_f64().unwrap_or(f64::NAN))),
        Json::String(s) => Value::str(s),
        Json::Array(items) => Value::list(items.iter().map(to_value)),
        Json::Object(map) => Value::array(to_array(map)),
    }
}

fn to_array(map: &Map<String, Json>) -> Array {
    let mut a = Array::with_capacity(map.len());
    for (k, v) in map {
        // Numeric-looking keys become integer keys, as in PHP arrays.
        a.insert(Key::from_str_normalized(k), to_value(v));
    }
    a
}

fn build(options: &Map<String, Json>) -> Result<TwigEngine, Json> {
    let bool_opt = |k: &str| options.get(k).and_then(Json::as_bool);
    let mut builder = Environment::builder();
    if let Some(b) = bool_opt("debug") {
        builder = builder.debug(b);
    }
    if let Some(b) = bool_opt("strict_variables") {
        builder = builder.strict_variables(b);
    }
    if let Some(b) = bool_opt("auto_reload") {
        builder = builder.auto_reload(b);
    }
    if let Some(b) = bool_opt("relative_template_names") {
        builder = builder.relative_template_names(b);
    }
    if let Some(a) = options.get("autoescape") {
        let a = a
            .as_str()
            .ok_or_else(|| api_error("api", "`autoescape` must be a string"))?;
        builder = builder.autoescape(match a {
            "false" | "off" | "" => Autoescape::Off,
            "name" => Autoescape::Name,
            strategy => Autoescape::Strategy(strategy.to_owned()),
        });
    }

    let mut memory = None;
    match options.get("templates_dir").and_then(Json::as_str) {
        Some(dir) => builder = builder.templates_dir(dir),
        None => {
            let loader = Arc::new(ArrayLoader::new());
            if let Some(Json::Object(tpls)) = options.get("templates") {
                for (name, src) in tpls {
                    let src = src.as_str().ok_or_else(|| {
                        api_error("api", format!("template `{name}` must be a string"))
                    })?;
                    loader.set_template(name.as_str(), src);
                }
            }
            builder = builder.loader(loader.clone());
            memory = Some(loader);
        }
    }
    let env = builder.build().map_err(|e| error_json(&e))?;
    Ok(TwigEngine { env, memory })
}

/// Creates an engine from a JSON options object (`NULL` or `""` for the defaults).
///
/// Options: `templates_dir` (string), `templates` (object name → source; in-memory mode only),
/// `debug`, `strict_variables`, `auto_reload`, `relative_template_names` (bool),
/// `autoescape` (`"html"`, `"js"`, `"css"`, `"url"`, `"html_attr"`, `"name"` or `"off"`).
/// Returns `NULL` on failure and fills `*err`.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn twig_engine_new(
    options_json: *const c_char,
    err: *mut *mut c_char,
) -> *mut TwigEngine {
    let mut out: *mut TwigEngine = ptr::null_mut();
    let slot = &mut out;
    unsafe {
        guarded(err, || {
            let opts: Json = if options_json.is_null() {
                json!({})
            } else {
                let s = arg(options_json, "options_json")?;
                if s.trim().is_empty() {
                    json!({})
                } else {
                    serde_json::from_str(s)
                        .map_err(|e| api_error("api", format!("invalid options JSON: {e}")))?
                }
            };
            let map = opts
                .as_object()
                .ok_or_else(|| api_error("api", "options must be a JSON object"))?;
            *slot = Box::into_raw(Box::new(build(map)?));
            Ok(())
        });
    }
    out
}

/// Destroys an engine. `NULL` is a no-op.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn twig_engine_free(engine: *mut TwigEngine) {
    if !engine.is_null() {
        let _ = catch_unwind(AssertUnwindSafe(|| drop(unsafe { Box::from_raw(engine) })));
    }
}

/// Adds or replaces an in-memory template. Fails for engines created with `templates_dir`.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn twig_engine_set_template(
    engine: *mut TwigEngine,
    name: *const c_char,
    source: *const c_char,
    err: *mut *mut c_char,
) -> c_int {
    unsafe {
        guarded(err, || {
            let engine = engine
                .as_ref()
                .ok_or_else(|| api_error("api", "engine is NULL"))?;
            let name = arg(name, "name")?;
            let source = arg(source, "source")?;
            let mem = engine.memory.as_ref().ok_or_else(|| {
                api_error("api", "set_template needs an in-memory engine (no templates_dir)")
            })?;
            mem.set_template(name, source);
            Ok(())
        })
    }
}

/// Renders the template `name` with `context_json` (a JSON object, or `NULL` for none).
/// On success `*out` holds the output; free it with [`twig_string_free`].
#[unsafe(no_mangle)]
pub unsafe extern "C" fn twig_engine_render(
    engine: *const TwigEngine,
    name: *const c_char,
    context_json: *const c_char,
    out: *mut *mut c_char,
    err: *mut *mut c_char,
) -> c_int {
    unsafe {
        guarded(err, || {
            let engine = engine
                .as_ref()
                .ok_or_else(|| api_error("api", "engine is NULL"))?;
            if out.is_null() {
                return Err(api_error("api", "`out` must not be NULL"));
            }
            let name = arg(name, "name")?;
            let ctx = if context_json.is_null() {
                Array::new()
            } else {
                let s = arg(context_json, "context_json")?;
                if s.trim().is_empty() {
                    Array::new()
                } else {
                    match serde_json::from_str::<Json>(s) {
                        Ok(Json::Object(m)) => to_array(&m),
                        Ok(_) => return Err(api_error("api", "context must be a JSON object")),
                        Err(e) => {
                            return Err(api_error("api", format!("invalid context JSON: {e}")));
                        }
                    }
                }
            };
            let html = engine.env.render(name, &ctx).map_err(|e| error_json(&e))?;
            *out = into_c(html);
            Ok(())
        })
    }
}

/// The version of the bound `twig-rs` crate's FFI layer (static string, do not free).
#[unsafe(no_mangle)]
pub extern "C" fn twig_ffi_version() -> *const c_char {
    concat!(env!("CARGO_PKG_VERSION"), "\0").as_ptr().cast()
}

/// Frees a string returned through `out` or `err`. `NULL` is a no-op.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn twig_string_free(s: *mut c_char) {
    if !s.is_null() {
        drop(unsafe { CString::from_raw(s) });
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn c(s: &str) -> CString {
        CString::new(s).unwrap()
    }
    unsafe fn take(p: *mut c_char) -> String {
        let s = unsafe { CStr::from_ptr(p) }.to_string_lossy().into_owned();
        unsafe { twig_string_free(p) };
        s
    }

    #[test]
    fn renders_and_reports_errors() {
        unsafe {
            let mut err = ptr::null_mut();
            let opts = c(r#"{"templates":{"a.twig":"Hi {{ n|upper }} {{ items|join(',') }}"}}"#);
            let e = twig_engine_new(opts.as_ptr(), &mut err);
            assert!(!e.is_null());
            let mut out = ptr::null_mut();
            let ctx = c(r#"{"n":"x","items":[1,2]}"#);
            assert_eq!(twig_engine_render(e, c("a.twig").as_ptr(), ctx.as_ptr(), &mut out, &mut err), 0);
            assert_eq!(take(out), "Hi X 1,2");
            let mut out = ptr::null_mut();
            assert_eq!(twig_engine_render(e, c("nope.twig").as_ptr(), ptr::null(), &mut out, &mut err), 1);
            let j: Json = serde_json::from_str(&take(err)).unwrap();
            assert_eq!(j["kind"], "loader");
            assert_eq!(j["missing_template"], "nope.twig");
            twig_engine_free(e);
        }
    }
}

/* C ABI of twig-ffi (see ffi/src/lib.rs). All strings are NUL-terminated UTF-8.
 * Functions return 0 on success, non-zero on failure; failures are a JSON object in *err.
 * Strings written to *out / *err are owned by the library: release with twig_string_free. */
#ifndef TWIG_FFI_H
#define TWIG_FFI_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct TwigEngine TwigEngine;

TwigEngine *twig_engine_new(const char *options_json, char **err);
void twig_engine_free(TwigEngine *engine);
int twig_engine_set_template(TwigEngine *engine, const char *name, const char *source, char **err);
int twig_engine_render(const TwigEngine *engine, const char *name, const char *context_json,
                       char **out, char **err);
/* Host callbacks. args_json: JSON array of arguments. On success set *out to a JSON value, on
 * failure *err to a message; allocate both with twig_string_dup. Return 0 on success.
 * kind: 0 filter, 1 function, 2 test. */
typedef int (*twig_callback_fn)(uintptr_t handle, char *args_json, char **out, char **err);
int twig_engine_register(TwigEngine *engine, int kind, const char *name, const char *spec_json,
                         twig_callback_fn callback, uintptr_t handle, char **err);
char *twig_string_dup(const char *s);

const char *twig_ffi_version(void);
void twig_string_free(char *s);

#ifdef __cplusplus
}
#endif
#endif

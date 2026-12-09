package twig

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestRender(t *testing.T) {
	e, err := New(Options{Templates: map[string]string{
		"hello.twig": "Hello {{ name|title }}! {% for i in items %}{{ i * 2 }}{% if not loop.last %},{% endif %}{% endfor %}",
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	got, err := e.Render("hello.twig", map[string]any{"name": "twig", "items": []int{1, 2, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "Hello Twig! 2,4,6"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAutoescape(t *testing.T) {
	e, _ := New(Options{Templates: map[string]string{"a": "{{ x }}"}})
	defer e.Close()
	if got, _ := e.Render("a", map[string]any{"x": "<b>"}); got != "&lt;b&gt;" {
		t.Fatalf("got %q", got)
	}
	off, _ := New(Options{Autoescape: "off", Templates: map[string]string{"a": "{{ x }}"}})
	defer off.Close()
	if got, _ := off.Render("a", map[string]any{"x": "<b>"}); got != "<b>" {
		t.Fatalf("got %q", got)
	}
}

func TestErrors(t *testing.T) {
	e, _ := New(Options{Templates: map[string]string{"bad.twig": "a\n{{ 1 |nope }}"}})
	defer e.Close()

	_, err := e.Render("missing.twig", nil)
	var te *Error
	if !errors.As(err, &te) || te.Kind != "loader" || te.MissingTemplate != "missing.twig" {
		t.Fatalf("loader error: %#v", err)
	}
	_, err = e.Render("bad.twig", nil)
	if !errors.As(err, &te) || te.Kind != "syntax" || te.TemplateName != "bad.twig" || te.Line != 2 {
		t.Fatalf("syntax error: %#v", err)
	}
}

func TestDirAndSetTemplate(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p.twig"), []byte("dir:{{ v }}"), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := New(Options{TemplatesDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if got, err := e.Render("p.twig", map[string]any{"v": 1}); err != nil || got != "dir:1" {
		t.Fatalf("got %q, %v", got, err)
	}
	if err := e.SetTemplate("x", "y"); err == nil {
		t.Fatal("SetTemplate must fail in directory mode")
	}
	m, _ := New(Options{})
	defer m.Close()
	if err := m.SetTemplate("x", "{{ 'a'|upper }}"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Render("x", nil); got != "A" {
		t.Fatalf("got %q", got)
	}
}

func TestConcurrentAndClose(t *testing.T) {
	e, _ := New(Options{Templates: map[string]string{"a": "{{ n }}"}})
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := e.Render("a", map[string]any{"n": i}); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	e.Close()
	e.Close()
	if _, err := e.Render("a", nil); err == nil {
		t.Fatal("render after Close must fail")
	}
}

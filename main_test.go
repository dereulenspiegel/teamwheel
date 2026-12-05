package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStripWheelPrefix(t *testing.T) {
	t.Run("strip valid prefix", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/w/foosession/index.html", nil)
		next := func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "index.html" {
				t.Fail()
			}
		}

		h := stripWheelPrefix(`^/w/[a-zA-Z]+/`, next)

		w := httptest.NewRecorder()
		h(w, r)
	})

	t.Run("non matching prefix", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/w/foosession/index.html", nil)
		next := func(w http.ResponseWriter, r *http.Request) {
			t.Fail()
		}

		h := stripWheelPrefix(`^/baz/[a-zA-Z]+/`, next)

		w := httptest.NewRecorder()
		h(w, r)
		resp := w.Result()
		if resp.StatusCode != http.StatusNotFound {
			t.Fail()
		}
	})
}

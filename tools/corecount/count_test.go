package main

import (
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
)

func TestCount(t *testing.T) {
	t.Parallel()
	file := func(body string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("package main\n\nfunc f(a []int, err error, c chan int) {\n" + body + "}\n")}
	}
	for name, tt := range map[string]struct {
		files fstest.MapFS
		want  counts
	}{
		"nothing":       {fstest.MapFS{}, counts{}},
		"two branches":  {fstest.MapFS{"a.go": file("for range a {\n}\nif len(a) > 0 {\n}\n")}, counts{Lines: 8}},
		"three":         {fstest.MapFS{"a.go": file("for range a {\n}\nif len(a) > 0 {\n} else if len(a) < 0 {\n}\n")}, counts{Lines: 9, Branching: 1}},
		"a switch once": {fstest.MapFS{"a.go": file("switch len(a) {\ncase 1:\ncase 2:\ncase 3:\n}\nselect {\ncase <-c:\n}\n")}, counts{Lines: 12}},
		"inside a function literal, and a type switch": {fstest.MapFS{
			"a.go": file("go func() {\nfor {\n}\n}()\nswitch any(a).(type) {\n}\nselect {}\n"),
		}, counts{Lines: 11, Branching: 1}},
		"error checks aside": {fstest.MapFS{"a.go": file("if err != nil {\n}\nif err == nil && !(x.askErr != nil) {\n}\nif err := g(); (err != nil) {\n}\n" +
			"for range a {\n}\nif a != nil {\n}\n")}, counts{Lines: 14}},
		"asking which error it is counts": {fstest.MapFS{"a.go": file("if errors.Is(err, io.EOF) {\n}\nif errors.As(err, &a) {\n}\nif err != nil && len(a) > 0 {\n}\n")}, counts{Lines: 10, Branching: 1}},
		"tests and other files are left out, every other file counted": {fstest.MapFS{
			"a_test.go": file("for {\n}\nfor {\n}\nfor {\n}\n"), "Dockerfile": {Data: []byte("FROM x\n")},
			"sub/b.go": {Data: []byte("//go:build never\n\npackage b\n")},
		}, counts{Lines: 3}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := count(tt.files)
			if err != nil {
				t.Fatalf("count: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("counts (-want +got):\n%s", diff)
			}
		})
	}
}

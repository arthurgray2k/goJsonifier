package jsonifier

import (
	"bytes"
	"testing"
)

var benchmarkData = []byte(`{"string":"hello","number":123,"boolean":true,"array":[1,2,3,4,5,6,7,8,9,10],"object":{"nested":true,"level2":{"level3":false}},"description":"a moderately complex json object for benchmarking purposes to ensure reliable results and fair performance evaluations."}`)
var benchmarkNDJSON = []byte(`{"id":1,"name":"test1"}` + "\n" + `{"id":2,"name":"test2"}` + "\n" + `{"id":3,"name":"test3"}` + "\n" + `{"id":4,"name":"test4"}` + "\n" + `{"id":5,"name":"test5"}` + "\n")
var benchmarkArray = []byte(`[{"id":1,"name":"test1"},{"id":2,"name":"test2"},{"id":3,"name":"test3"},{"id":4,"name":"test4"},{"id":5,"name":"test5"}]`)

func BenchmarkPretty(b *testing.B) {
	j := New()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = j.Pretty(benchmarkData)
	}
}

func BenchmarkMinify(b *testing.B) {
	j := New()
	prettyData, _ := j.Pretty(benchmarkData)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = j.Minify(prettyData)
	}
}

func BenchmarkToNDJSON(b *testing.B) {
	j := New()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = j.ToNDJSON(benchmarkArray)
	}
}

func BenchmarkFromNDJSON(b *testing.B) {
	j := New()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = j.FromNDJSON(benchmarkNDJSON)
	}
}

func BenchmarkValidate(b *testing.B) {
	j := New()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = j.Validate(benchmarkData)
	}
}

func BenchmarkMinifyStream(b *testing.B) {
	j := New()
	prettyData, _ := j.Pretty(benchmarkData)
	var buf bytes.Buffer
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(prettyData)
		buf.Reset()
		_ = j.MinifyStream(r, &buf)
	}
}

func BenchmarkPrettyStream(b *testing.B) {
	j := New()
	var buf bytes.Buffer
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(benchmarkData)
		buf.Reset()
		_ = j.PrettyStream(r, &buf)
	}
}

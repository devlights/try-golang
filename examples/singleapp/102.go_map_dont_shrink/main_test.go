package main

import (
	"maps"
	"runtime"
	"testing"
)

const (
	total = 1_000_000
	keep  = 1_000
)

type (
	Value [64]byte
)

/*
$ task -d examples/singleapp/102.go_map_dont_shrink

task: [default] go test -bench . -benchmem -benchtime=5x -run '^$'
goos: linux
goarch: amd64
pkg: github.com/devlights/try-golang/examples/singleapp/102.go_map_dont_shrink
cpu: Intel(R) Core(TM) Ultra 5 125H
BenchmarkDeleteOnly-18                 5         380291873 ns/op               159.8 retainedMB 335021636 B/op      8205 allocs/op
BenchmarkShrink-18                     5         401123458 ns/op              0.1573 retainedMB 335022104 B/op      8209 allocs/op
*/

// BenchmarkDeleteOnly は、map操作でshrink処理を行わずにキーの削除のみをした場合のベンチマークです。
func BenchmarkDeleteOnly(b *testing.B) {
	var (
		before   int64
		retained int64
	)
	for b.Loop() {
		b.StopTimer()
		{
			before = heap()
		}
		b.StartTimer()
		var (
			m map[int]Value
		)
		{
			// キーの削除は行うがマップ自体はそのまま
			m = fill()
			del(m)
		}
		b.StopTimer()
		{
			retained = heap() - before
			runtime.KeepAlive(m)
		}
		b.StartTimer()
	}

	b.ReportMetric(mb(retained), "retainedMB")
}

// BenchmarkShrink は、map操作でshrink処理を行った場合のベンチマークです。
func BenchmarkShrink(b *testing.B) {
	var (
		before   int64
		retained int64
	)
	for b.Loop() {
		b.StopTimer()
		{
			before = heap()
		}
		b.StartTimer()
		var (
			m  map[int]Value
			m2 map[int]Value
		)
		{
			// 元マップから新マップに存命するキーを移し替え
			m = fill()
			del(m)
			m2 = shrink(m)
			m = nil // 旧 map の参照をすぐ切る
		}
		b.StopTimer()
		{
			retained = heap() - before
			runtime.KeepAlive(m2)
		}
		b.StartTimer()
	}

	b.ReportMetric(mb(retained), "retainedMB")
}

func shrink[K comparable, V any](old map[K]V) map[K]V {
	var (
		n = make(map[K]V, len(old))
	)
	maps.Copy(n, old)

	return n
}

func heap() int64 {
	// runtime.MemStats.HeapAlloc を安定した値にするためのおまじない
	runtime.GC() // 到達不能になったものを回収するが、ファイナライザ持ちのものは実行待ちとなる
	runtime.GC() // 1回目で実行待ちになったものとスイープ完了前の残りも回収させる

	var (
		ms runtime.MemStats
	)
	runtime.ReadMemStats(&ms)

	return int64(ms.HeapAlloc)
}

func fill() map[int]Value {
	var (
		m = make(map[int]Value)
	)
	for i := range total {
		m[i] = Value{}
	}

	return m
}

func del(m map[int]Value) {
	for i := keep; i < total; i++ {
		delete(m, i)
	}
}

func mb(v int64) float64 {
	return float64(v) / 1024 / 1024
}

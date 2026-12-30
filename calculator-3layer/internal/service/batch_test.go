package service

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func makeCSV(n int) string {
	var b strings.Builder
	b.WriteString("first_num,second_num,op\n")
	ops := []string{"+", "-", "*", "/"}
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "%d,%d,%s\n", i, i%10, ops[i%4]) // kuch rows zero se divide
	}
	return b.String()
}

// dono tareeqon ka jawab same aur order sahi hona chahiye
func TestSameResults(t *testing.T) {
	data := makeCSV(1000)
	seq, err1 := processSequential(context.Background(), strings.NewReader(data))
	con, err2 := processConcurrent(context.Background(), strings.NewReader(data))
	if err1 != nil || err2 != nil || !reflect.DeepEqual(seq, con) {
		t.Fatal("results alag hain", err1, err2)
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := processSequential(ctx, strings.NewReader(makeCSV(100))); err == nil {
		t.Fatal("cancel ka error aana chahiye")
	}
	// concurrent: cancel par atakna nahi chahiye
	processConcurrent(ctx, strings.NewReader(makeCSV(100)))
}

func BenchmarkBatch(b *testing.B) {
	for _, n := range []int{100, 10000, 100000} {
		data := makeCSV(n)
		b.Run(fmt.Sprintf("sequential-%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				processSequential(context.Background(), strings.NewReader(data))
			}
		})
		b.Run(fmt.Sprintf("concurrent-%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				processConcurrent(context.Background(), strings.NewReader(data))
			}
		})
	}
}

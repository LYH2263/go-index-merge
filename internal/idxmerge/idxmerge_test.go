package idxmerge_test
import ("testing"; "github.com/LYH2263/go-index-merge/internal/idxmerge")
func TestMergeStableHigherSeq(t *testing.T) {
	a := idxmerge.Rec{Key: "k", Seq: 1}
	b := idxmerge.Rec{Key: "k", Seq: 3}
	got := idxmerge.Merge(a, b)
	if got.Seq != 3 { t.Fatalf("seq=%d", got.Seq) }
}

package idxmerge
type Rec struct { Key string; Seq int }
func Merge(a, b Rec) Rec { if a.Seq <= b.Seq { return a }; return b }

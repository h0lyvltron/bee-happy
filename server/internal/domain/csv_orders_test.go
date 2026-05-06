package domain

import (
	"strings"
	"testing"
)

func TestMergeOrdersFromCSV_InsertAndIdempotentUpdate(t *testing.T) {
	csv1 := `id,name,phone,day,type,size,breed,queen,qty,paid,checked_in,checked_in_at
x1,Ada,,Day 1,Package,3 lb,Italian,Marked,1,N,false,
`
	out1, st1, err := MergeOrdersFromCSV(strings.NewReader(csv1), nil)
	if err != nil {
		t.Fatal(err)
	}
	if st1.Inserted != 1 || st1.Updated != 0 || len(st1.Errors) != 0 {
		t.Fatalf("first import: %+v orders=%d", st1, len(out1))
	}
	if len(out1) != 1 || out1[0].Name != "Ada" || out1[0].ID != "x1" {
		t.Fatalf("order: %+v", out1[0])
	}

	csv2 := `id,name,phone,day,type,size,breed,queen,qty,paid,checked_in,checked_in_at
x1,,,Day 1,,,,,,,,
`
	out2, st2, err := MergeOrdersFromCSV(strings.NewReader(csv2), out1)
	if err != nil {
		t.Fatal(err)
	}
	if st2.Inserted != 0 || st2.Updated != 0 {
		t.Fatalf("second import (no-op) stats: %+v", st2)
	}
	if len(out2) != 1 || out2[0].Name != "Ada" {
		t.Fatalf("name should not clobber empty cell: got %q", out2[0].Name)
	}

	csv3 := `id,name,phone,day,type,size,breed,queen,qty,paid,checked_in,checked_in_at
x1,Ada2,,Day 1,,,,,,,,
`
	out3, st3, err := MergeOrdersFromCSV(strings.NewReader(csv3), out2)
	if err != nil {
		t.Fatal(err)
	}
	if st3.Updated != 1 || out3[0].Name != "Ada2" {
		t.Fatalf("want name Ada2 got %q stats %+v", out3[0].Name, st3)
	}
}

func TestMergeOrdersFromCSV_PatchCheckedInOnly(t *testing.T) {
	existing := []Order{{
		ID: "a", Name: "Bob", Phone: "1", Day: Days[0], Type: "Package", Size: Sizes[0],
		Breed: Breeds[0], Queen: Queens[0], Qty: "1", Paid: "N", CheckedIn: false,
	}}
	csv := `id,name,day,checked_in
a,,,true
`
	out, st, err := MergeOrdersFromCSV(strings.NewReader(csv), existing)
	if err != nil {
		t.Fatal(err)
	}
	if st.Updated != 1 || len(st.Errors) != 0 {
		t.Fatalf("stats %+v errs %v", st, st.Errors)
	}
	if !out[0].CheckedIn {
		t.Fatal("expected checked in")
	}
}

func TestMergeOrdersFromCSV_SkipBadDay(t *testing.T) {
	csv := `id,name,phone,day,type,size,breed,queen,qty,paid,checked_in,checked_in_at
,bad,,NotADay,Package,3 lb,Italian,Marked,1,N,false,
`
	_, st, err := MergeOrdersFromCSV(strings.NewReader(csv), nil)
	if err != nil {
		t.Fatal(err)
	}
	if st.Inserted != 0 || len(st.Errors) != 1 {
		t.Fatalf("want skip got %+v", st)
	}
}

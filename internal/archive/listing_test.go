package archive

import "testing"

func TestValidateListBounds(t *testing.T) {
	fp := Fingerprint{UUID: "00000000000000000000000000000001", Length: 100}
	valid := Response{Version: 1, Fingerprint: fp, Begin: 10, End: 400, Next: 210, HasMore: true,
		Rows: []Row{{Path: "file", MIME: "text/plain"}}}
	if err := ValidateList(valid, fp, 10, 10, 400); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Response){
		func(r *Response) { r.Next = 211 },
		func(r *Response) { r.Next = 10 },
		func(r *Response) { r.HasMore = false },
		func(r *Response) { r.End = 1 << 32 },
		func(r *Response) { r.Fingerprint.UUID = "00000000000000000000000000000002" },
		func(r *Response) { r.Rows = make([]Row, 51) },
		func(r *Response) { r.Rows = []Row{{Path: "file"}} },
		func(r *Response) { r.Rows = []Row{{Path: "\xff", MIME: "text/plain"}} },
		func(r *Response) { r.Rows = []Row{{Error: "unexpected"}} },
	} {
		bad := valid
		mutate(&bad)
		if err := ValidateList(bad, fp, 10, 10, 400); err == nil {
			t.Fatalf("invalid response accepted: %+v", bad)
		}
	}
}

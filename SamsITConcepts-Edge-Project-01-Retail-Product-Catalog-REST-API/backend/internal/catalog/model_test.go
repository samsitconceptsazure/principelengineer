package catalog

import "testing"

func ptr[T any](v T) *T { return &v }
func validInput() Input {
	return Input{SKU: "abc-01", Name: " Rice ", Category: " Grocery ", PriceMinor: ptr(int64(999)), Stock: ptr(int32(0)), Active: ptr(false)}
}
func TestInputValidation(t *testing.T) {
	i := validInput()
	if e := i.NormalizeAndValidate(); e != nil || i.SKU != "ABC-01" || i.Name != "Rice" {
		t.Fatalf("normalize: %+v %v", i, e)
	}
	cases := map[string]func(*Input){"bad SKU": func(i *Input) { i.SKU = "a!" }, "short name": func(i *Input) { i.Name = "x" }, "blank category": func(i *Input) { i.Category = " " }, "missing price": func(i *Input) { i.PriceMinor = nil }, "negative price": func(i *Input) { i.PriceMinor = ptr(int64(-1)) }, "negative stock": func(i *Input) { i.Stock = ptr(int32(-1)) }, "missing active": func(i *Input) { i.Active = nil }}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			i := validInput()
			edit(&i)
			if i.NormalizeAndValidate() == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}

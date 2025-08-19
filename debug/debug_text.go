package debug

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Fatalf("Add(2,3) = %d; want %d", got, want)
	}
}

func TestSub(t *testing.T) {
	got := Sub(5, 3)
	want := 2
	if got != want {
		t.Fatalf("Sub(5,3) = %d; want %d", got, want)
	}
}

func TestMul(t *testing.T) {
	got := Mul(3, 4)
	want := 12
	// INTENTIONAL FAILURE (change want to 11 to see a failing test demo)
	// For demo, set wrong expectation:
	// want = 11
	if got != want {
		t.Fatalf("Mul(3,4) = %d; want %d", got, want)
	}
}

func TestDiv(t *testing.T) {
	got, err := Div(10, 2)
	if err != nil {
		t.Fatalf("Div error: %v", err)
	}
	want := 5
	if got != want {
		t.Fatalf("Div(10,2) = %d; want %d", got, want)
	}
}

func TestDivByZero(t *testing.T) {
	_, err := Div(10, 0)
	if err == nil {
		t.Fatalf("expected error on divide by zero")
	}
}

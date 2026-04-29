package calculator

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5.0

	if got != want {
		t.Errorf("Add(2, 3) = %v; want %v", got, want)
	}
}

func TestSubtract(t *testing.T) {
	got := Subtract(10, 4)
	want := 6.0

	if got != want {
		t.Errorf("Subtract(10, 4) = %v; want %v", got, want)
	}
}

func TestMultiply(t *testing.T) {
	got := Multiply(3, 4)
	want := 12.0

	if got != want {
		t.Errorf("Multiply(3, 4) = %v; want %v", got, want)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	want := 5.0

	if err != nil {
		t.Fatalf("Divide(10, 2) returned error: %v", err)
	}

	if got != want {
		t.Errorf("Divide(10, 2) = %v; want %v", got, want)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(10, 0)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

package main

import "testing"

func TestNumericButtons(t *testing.T) {
	button := newButton("[1]")
	if button.Push(0) != 1 {
		t.Errorf("expected 1, got %d", button.Push(0))
	}
	button = newButton("[2]")
	if button.Push(0) != 2 {
		t.Errorf("expected 2, got %d", button.Push(0))
	}
	button = newButton("[3]")
	if button.Push(0) != 3 {
		t.Errorf("expected 3, got %d", button.Push(0))
	}
}

func TestMultiplicationButton(t *testing.T) {
	button := newButton("[*2]")
	if button.Push(3) != 6 {
		t.Errorf("expected 6 from %s, got %d", button, button.Push(3))
	}
}
func TestDivisionButton(t *testing.T) {
	button := newButton("[/7]")
	if button.Push(118) != 16 {
		t.Errorf("expected 16, got %d", button.Push(118))
	}
}
func TestReplaceButton(t *testing.T) {
	button := newButton("[1->8]")
	if button.Push(101) != 808 {
		t.Errorf("expected 808, got %d", button.Push(101))
	}
}
func TestOctalButton(t *testing.T) {
	button := newButton("[oct]")
	if button.Push(123) != 173 {
		t.Errorf("expected 173, got %d", button.Push(123))
	}
	if button.Push(173) != 255 {
		t.Errorf("expected 255, got %d", button.Push(173))
	}
}
func TestBackspaceButton(t *testing.T) {
	button := newButton("[bksp]")
	if button.Push(123) != 12 {
		t.Errorf("expected 12, got %d", button.Push(123))
	}
}

func TestPushAllButtons(t *testing.T) {
	buttons := []button{
		newButton("[1]"),
		newButton("[*2]"),
		newButton("[/3]"),
	}
	m := &machine{
		buttons: buttons,
		value:   6,
	}
	results := m.PushAllButtons()
	expected := newSet()
	expected.Add(61) // 6 pushed with [1]
	expected.Add(12) // 6 pushed with [*2]
	expected.Add(2)  // 6 pushed with [/3]
	for n := range expected {
		if _, ok := results[n]; !ok {
			t.Errorf("expected result %d not found", n)
		}
	}
}

package parser

import "testing"

func TestNewParser(t *testing.T) {
	p := NewParser()
	if p == nil {
		t.Fatal("Expected parser instance, got nil")
	}
}

func TestParse(t *testing.T) {
	p := NewParser()

	// Test with valid data
	result, err := p.Parse("test")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "test" {
		t.Errorf("Expected 'test', got %v", result)
	}

	// Test with empty data
	_, err = p.Parse("")
	if err == nil {
		t.Error("Expected error for empty data")
	}
}

func TestParserString(t *testing.T) {
	p := NewParser()
	expected := "CurrencyParser Parser"
	if p.String() != expected {
		t.Errorf("Expected '%s', got '%s'", expected, p.String())
	}
}

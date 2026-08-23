package line

import "testing"

func TestValidateLineError(t *testing.T) {
	p := coatedParams()
	p.Resistance = 0
	err := p.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want error")
	}
	if !IsLineError(err) {
		t.Errorf("Validate() type %T, want *LineError", err)
	}
}

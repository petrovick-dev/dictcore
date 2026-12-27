package car

import "testing"

func TestValidate(t *testing.T) {
	valid := Car{Brand: "Ford", Model: "Model T", Year: MinYear, Color: "black"}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid car rejected: %v", err)
	}
	for _, value := range []Car{
		{Brand: "", Model: "model", Year: 2020, Color: "red"},
		{Brand: "brand", Model: "model", Year: MinYear - 1, Color: "red"},
		{Brand: "brand", Model: "model", Year: MaxYear + 1, Color: "red"},
	} {
		if err := value.Validate(); err != ErrInvalidCar {
			t.Errorf("expected ErrInvalidCar, got %v", err)
		}
	}
}

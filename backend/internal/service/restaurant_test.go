package service

import (
	"errors"
	"github.com/IvanCringe/Booking-System/backend/internal/domain"
	"strings"
	"testing"
)

func TestIsValidPhone(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		want  bool
	}{
		{"с плюсом", "+79991234567", true},
		{"с восьмеркой", "89991234567", true},
		{"пустая строка", "", false},
		{"слишком короткий", "8999123456", false},
		{"слишком длинный", "899912345678", false},
		{"буквы внутри", "8999abc4567", false},
		{"плюс вместо цифры", "8+999123456", false},
		{"минус вместо цифры", "8-999123456", false},
		{"семерка без плюса", "79991234567", false},
		{"плюс и восьмерка", "+89991234567", false},
		{"пробелы", "8 999 123 45 67", false},
		{"скобки и дефисы", "8(999)123-45-67", false},
		{"только префикс", "+7", false},
		{"только восьмерка", "8", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isValidPhone(tc.phone)
			if got != tc.want {
				t.Errorf("phone %q: got %v, want %v", tc.phone, got, tc.want)
			}
		})
	}
}

func TestValidateRestaurant(t *testing.T) {
	tests := []struct {
		testName   string
		restaurant domain.Restaurant
		wantErr    error
	}{
		{"телефон с восьмеркой", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: "г. Москва, ул. Арбат д. 44", Phone: "89541483210"}, nil},
		{"телефон с плюсом", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: "г. Москва, ул. Арбат д. 44", Phone: "+79541483210"}, nil},
		{"пустое имя", domain.Restaurant{OwnerId: 6, Name: "", Address: "г. Москва, ул. Арбат д. 44", Phone: "89541483210"}, ErrInvalidRestaurant},
		{"имя из пробелов", domain.Restaurant{OwnerId: 6, Name: "   ", Address: "г. Москва, ул. Арбат д. 44", Phone: "89541483210"}, ErrInvalidRestaurant},
		{"имя 150 символов", domain.Restaurant{OwnerId: 6, Name: strings.Repeat("а", 150), Address: "г. Москва, ул. Арбат д. 44", Phone: "89541483210"}, nil},
		{"имя 151 символ", domain.Restaurant{OwnerId: 6, Name: strings.Repeat("а", 151), Address: "г. Москва, ул. Арбат д. 44", Phone: "89541483210"}, ErrInvalidRestaurant},
		{"пустой адрес", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: "", Phone: "89541483210"}, ErrInvalidRestaurant},
		{"адрес из пробелов", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: "   ", Phone: "89541483210"}, ErrInvalidRestaurant},
		{"адрес 255 символов", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: strings.Repeat("а", 255), Phone: "89541483210"}, nil},
		{"адрес 256 символов", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: strings.Repeat("а", 256), Phone: "89541483210"}, ErrInvalidRestaurant},
		{"пустой телефон", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: "г. Москва, ул. Арбат д. 44", Phone: ""}, ErrInvalidRestaurant},
		{"плохой телефон", domain.Restaurant{OwnerId: 6, Name: "Суши-бар", Address: "г. Москва, ул. Арбат д. 44", Phone: "123"}, ErrInvalidRestaurant},
		{"владелец ноль", domain.Restaurant{OwnerId: 0, Name: "Суши-бар", Address: "г. Москва, ул. Арбат д. 44", Phone: "89541483210"}, ErrInvalidRestaurant},
		{"владелец отрицательный", domain.Restaurant{OwnerId: -1, Name: "Суши-бар", Address: "г. Москва, ул. Арбат д. 44", Phone: "89541483210"}, ErrInvalidRestaurant},
	}

	for _, tc := range tests {
		t.Run(tc.testName, func(t *testing.T) {
			got := validateRestaurant(tc.restaurant)
			if !errors.Is(got, tc.wantErr) {
				t.Errorf("phone %q, name %q, addres %q, ownerId %d: got %v, want %v", tc.restaurant.Phone, tc.restaurant.Name, tc.restaurant.Address, tc.restaurant.OwnerId, got, tc.wantErr)
			}
		})
	}
}

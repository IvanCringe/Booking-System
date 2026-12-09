package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/IvanCringe/Booking-System/backend/internal/domain"
)

// * Проверка валидации номера телефона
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

// * Проверка валидации данных ресторана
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
				t.Errorf("phone %q, name %q, address %q, ownerId %d: got %v, want %v",
					tc.restaurant.Phone,
					tc.restaurant.Name,
					tc.restaurant.Address,
					tc.restaurant.OwnerId,
					got,
					tc.wantErr,
				)
			}
		})
	}
}

// * Фейковый репозиторий для тестирования сервиса без БД
type fakeRestaurantRepo struct {
	called  bool              //* Был ли вызван репозиторий
	gotRest domain.Restaurant //* Переданный ресторан
	gotID   int64             //* Переданный ID
	err     error             //* Имитация ошибки репозитория
}

// * Создание ресторана с невалидными данными
func TestCreate_InvalidData(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	id, err := svc.Create(context.Background(), domain.Restaurant{})

	if !errors.Is(err, ErrInvalidRestaurant) {
		t.Errorf("ожидалась ErrInvalidRestaurant, получили %v", err)
	}
	if id != 0 {
		t.Errorf("ожидался id 0, получили %d", id)
	}
	if fake.called {
		t.Errorf("репозиторий не должен вызываться")
	}
}

// * Создание ресторана с валидными данными
func TestCreate_ValidData(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	restaurant := domain.Restaurant{
		OwnerId: 6,
		Name:    "Суши-бар",
		Address: "Москва, Арбат 44",
		Phone:   "89541483210",
	}

	svc := NewRestaurantService(fake)

	id, err := svc.Create(context.Background(), restaurant)

	if err != nil {
		t.Errorf("ожидался err nil, получили %v", err)
	}
	if id != 1 {
		t.Errorf("ожидался id 1, получили %d", id)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}
	if fake.gotRest != restaurant {
		t.Errorf("рестораны должны быть равны")
	}
}

// * Создание ресторана при ошибке репозитория
func TestCreate_RepoError(t *testing.T) {
	fake := &fakeRestaurantRepo{err: domain.ErrNotFound}
	svc := NewRestaurantService(fake)

	restaurant := domain.Restaurant{
		OwnerId: 6,
		Name:    "Суши-бар",
		Address: "Москва, Арбат 44",
		Phone:   "89541483210",
	}

	id, err := svc.Create(context.Background(), restaurant)

	if !errors.Is(err, fake.err) {
		t.Errorf("ожидался err %v, получили %v", fake.err, err)
	}
	if id != 0 {
		t.Errorf("ожидался id 0, получили %d", id)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}
}

// * Получение ресторана с невалидным ID
func TestGetByID_InvalidID(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	rest, err := svc.GetByID(context.Background(), -1)

	if !errors.Is(err, ErrInvalidID) {
		t.Errorf("ожидалась ErrInvalidID, получили %v", err)
	}
	if rest != nil {
		t.Errorf("ожидался rest nil, получили %v", rest)
	}
	if fake.called {
		t.Errorf("репозиторий не должен вызываться")
	}
}

// * Получение ресторана с валидным ID
func TestGetByID_ValidID(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	rest, err := svc.GetByID(context.Background(), 5)

	if err != nil {
		t.Errorf("ожидался err nil, получили %v", err)
	}
	if fake.gotID != 5 {
		t.Errorf("ожидался id 5, получили %d", fake.gotID)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}

	//* Проверка указателя перед обращением к полям
	if rest == nil {
		t.Fatalf("ресторан не должен быть пустым")
	}
	if rest.ID != 5 {
		t.Errorf("ожидался id 5, получили %d", rest.ID)
	}
}

// * Получение ресторана при ошибке репозитория
func TestGetByID_RepoError(t *testing.T) {
	fake := &fakeRestaurantRepo{err: domain.ErrNotFound}
	svc := NewRestaurantService(fake)

	rest, err := svc.GetByID(context.Background(), 5)

	if !errors.Is(err, fake.err) {
		t.Errorf("ожидался err %v, получили %v", fake.err, err)
	}
	if rest != nil {
		t.Errorf("ожидался nil, получили %v", rest)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}
}

// * Удаление ресторана с невалидным ID
func TestDelete_InvalidID(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	err := svc.Delete(context.Background(), 0)

	if !errors.Is(err, ErrInvalidID) {
		t.Errorf("ожидалась ErrInvalidID, получили %v", err)
	}
	if fake.called {
		t.Errorf("репозиторий не должен вызываться")
	}
}

// * Удаление ресторана с валидным ID
func TestDelete_ValidID(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	err := svc.Delete(context.Background(), 5)

	if err != nil {
		t.Errorf("ожидался err nil, получили %v", err)
	}
	if fake.gotID != 5 {
		t.Errorf("ожидался id 5, получили %d", fake.gotID)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}
}

// * Удаление ресторана при ошибке репозитория
func TestDelete_RepoError(t *testing.T) {
	fake := &fakeRestaurantRepo{err: domain.ErrNotFound}

	svc := NewRestaurantService(fake)
	err := svc.Delete(context.Background(), 5)

	if !errors.Is(err, fake.err) {
		t.Errorf("ожидался err %v, получили %v", fake.err, err)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}
}

// * Обновление ресторана с валидными данными
func TestUpdate_ValidData(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	restaurant := domain.Restaurant{
		ID:      10,
		OwnerId: 6,
		Name:    "Суши-бар",
		Address: "Москва, Арбат 44",
		Phone:   "89541483210",
	}

	svc := NewRestaurantService(fake)

	rest, err := svc.Update(context.Background(), 5, restaurant)

	if err != nil {
		t.Errorf("ожидался err nil, получили %v", err)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}

	//* Проверка замены ID ресторана на переданный ID
	restaurant.ID = 5

	if fake.gotRest != restaurant {
		t.Errorf("рестораны должны быть равны")
	}
	if rest == nil {
		t.Fatalf("ресторан не должен быть nil")
	}
	if *rest != restaurant {
		t.Errorf("возвращенный ресторан не совпадает с ожидаемым")
	}
}

// * Обновление ресторана с невалидным ID
func TestUpdate_InvalidID(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	rest, err := svc.Update(context.Background(), 0, domain.Restaurant{})

	if !errors.Is(err, ErrInvalidID) {
		t.Errorf("ожидался err ErrInvalidID, получили %v", err)
	}
	if rest != nil {
		t.Errorf("ожидался nil, получили %v", rest)
	}
	if fake.called {
		t.Errorf("репозиторий не должен вызываться")
	}
}

// * Обновление ресторана с невалидными данными
func TestUpdate_InvalidData(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	rest, err := svc.Update(context.Background(), 5, domain.Restaurant{})

	if !errors.Is(err, ErrInvalidRestaurant) {
		t.Errorf("ожидался err ErrInvalidRestaurant, получили %v", err)
	}
	if rest != nil {
		t.Errorf("ожидался nil, получили %v", rest)
	}
	if fake.called {
		t.Errorf("репозиторий не должен вызываться")
	}
}

// * Обновление ресторана при ошибке репозитория
func TestUpdate_RepoError(t *testing.T) {
	fake := &fakeRestaurantRepo{err: domain.ErrNotFound}
	svc := NewRestaurantService(fake)

	restaurant := domain.Restaurant{
		ID:      10,
		OwnerId: 6,
		Name:    "Суши-бар",
		Address: "Москва, Арбат 44",
		Phone:   "89541483210",
	}
	rest, err := svc.Update(context.Background(), 5, restaurant)

	if !errors.Is(err, fake.err) {
		t.Errorf("ожидался err %v, получили %v", fake.err, err)
	}
	if rest != nil {
		t.Errorf("ожидался nil, получили %v", rest)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}
}

// * Получение списка ресторанов
func TestList(t *testing.T) {
	fake := &fakeRestaurantRepo{}
	svc := NewRestaurantService(fake)

	restSlice, err := svc.List(context.Background())

	if err != nil {
		t.Errorf("ожидался err nil, получили %v", err)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}

	//* Проверка длины среза перед обращением к элементам
	if len(restSlice) != 2 {
		t.Fatalf("срез должен состоять из 2 элементов")
	}

	//* Проверка указателей перед обращением к полям
	if restSlice[0] == nil || restSlice[1] == nil {
		t.Fatalf("ресторан не должен быть nil")
	}
	if restSlice[0].ID != 1 || restSlice[1].ID != 2 {
		t.Errorf("получены неправильные ID ресторанов")
	}
}

// * Получение списка ресторанов при ошибке репозитория
func TestList_RepoError(t *testing.T) {
	fake := &fakeRestaurantRepo{err: domain.ErrNotFound}
	svc := NewRestaurantService(fake)

	restSlice, err := svc.List(context.Background())

	if !errors.Is(err, fake.err) {
		t.Errorf("ожидался err %v, получили %v", fake.err, err)
	}
	if restSlice != nil {
		t.Errorf("ожидался nil, получили %v", restSlice)
	}
	if !fake.called {
		t.Errorf("репозиторий должен вызываться")
	}
}

//* Методы фейкового репозитория

// * Получение ресторана по ID
func (f *fakeRestaurantRepo) GetByID(ctx context.Context, id int64) (*domain.Restaurant, error) {
	f.called = true
	f.gotID = id

	if f.err != nil {
		return nil, f.err
	}

	return &domain.Restaurant{ID: id}, nil
}

// * Создание ресторана
func (f *fakeRestaurantRepo) Create(ctx context.Context, r domain.Restaurant) (int64, error) {
	f.called = true
	f.gotRest = r

	if f.err != nil {
		return 0, f.err
	}

	return 1, nil
}

// * Получение списка ресторанов
func (f *fakeRestaurantRepo) List(ctx context.Context) ([]*domain.Restaurant, error) {
	f.called = true

	if f.err != nil {
		return nil, f.err
	}

	return []*domain.Restaurant{{ID: 1}, {ID: 2}}, nil
}

// * Обновление ресторана
func (f *fakeRestaurantRepo) Update(ctx context.Context, r domain.Restaurant) (*domain.Restaurant, error) {
	f.called = true
	f.gotRest = r

	if f.err != nil {
		return nil, f.err
	}

	return &r, nil
}

// * Удаление ресторана
func (f *fakeRestaurantRepo) Delete(ctx context.Context, id int64) error {
	f.called = true
	f.gotID = id

	if f.err != nil {
		return f.err
	}

	return nil
}

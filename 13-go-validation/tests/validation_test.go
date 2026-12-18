package tests

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate = validator.New()

func TestValidation(t *testing.T) {
	if validate == nil {
		t.Error("Validate is nil")
	}
}

func TestValidationField(t *testing.T) {
	user := "never"

	err := validate.Var(user, "required")
	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestValidateTwoField(t *testing.T) {
	password := "rahasia"
	confirmPassword := "rahasia"

	err := validate.VarWithValue(password, confirmPassword, "eqfield")
	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestMultiTag(t *testing.T) {
	user := "12345"

	err := validate.Var(user, "required,numeric")
	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestTagParameter(t *testing.T) {
	user := "999999999999999"

	err := validate.Var(user, "required,numeric,min=5,max=10")
	if err != nil {
		fmt.Println(err.Error())
	}
}

type LoginRequest struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=6"`
}

func TestValidateStruct(t *testing.T) {
	loginRequest := LoginRequest{
		Email:    "email@test.com",
		Password: "123456",
	}
	err := validate.Struct(loginRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestValidationErrors(t *testing.T) {
	loginRequest := LoginRequest{
		Email:    "emailtest.com",
		Password: "12345",
	}
	err := validate.Struct(loginRequest)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldErr := range validationErrors {
			fmt.Println("Error", fieldErr.Field(), "on tag", fieldErr.Tag(), "with error", fieldErr.Error())
		}
	}
}

type RegisterUser struct {
	Email           string `validate:"required,email"`
	Password        string `validate:"required,min=6"`
	ConfirmPassword string `validate:"required,min=6,eqfield=Password"`
}

func TestStructCrossField(t *testing.T) {

	registerRequest := RegisterUser{
		Email:           "email@test.com",
		Password:        "123456",
		ConfirmPassword: "123456",
	}
	err := validate.Struct(registerRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}

type Address struct {
	City    string `validate:"required"`
	Country string `validate:"required"`
}

type User struct {
	Id      string  `validate:"required"`
	Name    string  `validate:"required"`
	Address Address `validate:"required"`
}

func TestNestedStruct(t *testing.T) {
	user := User{
		Id:      "",
		Name:    "",
		Address: Address{},
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}

type Account struct {
	Id        string    `validate:"required"`
	Name      string    `validate:"required"`
	Addresses []Address `validate:"required,dive"`
	Hobbies   []string  `validate:"required,min=3,dive,required,min=3"`
}

func TestCollection(t *testing.T) {
	account := Account{
		Id:   "",
		Name: "",
		Addresses: []Address{
			{
				City:    "",
				Country: "",
			},
			{
				City:    "",
				Country: "",
			},
		},
	}
	err := validate.Struct(account)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestBasicCollection(t *testing.T) {
	account := Account{
		Id:   "",
		Name: "",
		Addresses: []Address{
			{
				City:    "",
				Country: "",
			},
			{
				City:    "",
				Country: "",
			},
		},
		Hobbies: []string{"Gaming", "Coding", "", "X"},
	}
	err := validate.Struct(account)

	if err != nil {
		fmt.Println(err.Error())
	}
}

type School struct {
	Name string `validate:"required"`
}

type UserInfo struct {
	Id        string            `validate:"required"`
	Name      string            `validate:"required"`
	Addresses []Address         `validate:"required,dive"`
	Hobbies   []string          `validate:"required,min=3,dive,required,min=3"`
	Schools   map[string]School `validate:"dive,keys,required,min=2,endkeys"`
}

func TestMap(t *testing.T) {
	account := UserInfo{
		Id:   "",
		Name: "",
		Addresses: []Address{
			{
				City:    "",
				Country: "",
			},
			{
				City:    "",
				Country: "",
			},
		},
		Hobbies: []string{"Gaming", "Coding", "", "X"},
		Schools: map[string]School{
			"SD": {
				Name: "SD Indonesia",
			},
			"SMP": {
				Name: "",
			},
			"": {
				Name: "",
			},
		},
	}
	err := validate.Struct(account)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestBasicMap(t *testing.T) {
	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}

	type School struct {
		Name string `validate:"required"`
	}

	type AppUser struct {
		Id        string            `validate:"required"`
		Name      string            `validate:"required"`
		Addresses []Address         `validate:"required,dive"`
		Hobbies   []string          `validate:"required,min=3,dive,required,min=3"`
		Schools   map[string]School `validate:"dive,keys,required,min=2,endkeys"`
		Wallet    map[string]int    `validate:"dive,keys,required,endkeys,required,gt=1001"`
	}

	account := AppUser{
		Id:   "",
		Name: "",
		Addresses: []Address{
			{
				City:    "",
				Country: "",
			},
			{
				City:    "",
				Country: "",
			},
		},
		Hobbies: []string{"Gaming", "Coding", "", "X"},
		Schools: map[string]School{

			"SD": {
				Name: "SD Indonesia",
			},
			"SMP": {
				Name: "",
			},
			"": {
				Name: "",
			},
		},
		Wallet: map[string]int{
			"BCA":     100000,
			"MANDIRI": 0,
			"":        1000,
		},
	}
	err := validate.Struct(account)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestAlias(t *testing.T) {
	validate.RegisterAlias("varchar", "required,max=255")

	type Seller struct {
		Id     string `validate:"varchar,min=5"`
		Name   string `validate:"varchar"`
		Owner  string `validate:"varchar"`
		Slogan string `validate:"varchar"`
	}

	seller := Seller{
		Id:     "10239821312",
		Name:   "",
		Owner:  "",
		Slogan: "",
	}

	err := validate.Struct(seller)

	if err != nil {
		fmt.Println(err.Error())
	}

}

func MustValidUsername(field validator.FieldLevel) bool {
	value, ok := field.Field().Interface().(string)
	if ok {
		if value != strings.ToUpper(value) {
			return false
		}
		if len(value) < 5 {
			return false
		}
	}

	return true
}

func TestCustomValidation(t *testing.T) {
	validate.RegisterValidation("username", MustValidUsername)

	type LoginReq struct {
		Username string `validate:"required,username"`
		Password string `validate:"required"`
	}

	req := LoginReq{
		Username: "TESTS",
		Password: "",
	}

	err := validate.Struct(req)

	if err != nil {
		fmt.Println(err.Error())
	}
}

var regexNumber = regexp.MustCompile("^[0-9]+$")

func MustValidPin(field validator.FieldLevel) bool {
	length, err := strconv.Atoi(field.Param())
	if err != nil {
		panic(err)
	}

	val := field.Field().String()

	if !regexNumber.MatchString(val) {
		return false
	}

	return len(val) == length
}

func TestPinValidation(t *testing.T) {
	validate.RegisterValidation("pin", MustValidPin)

	type Login struct {
		Phone string `validate:"required,number"`
		Pin   string `validate:"required,pin=6"`
	}

	req := Login{
		Phone: "",
		Pin:   "123456",
	}

	err := validate.Struct(req)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestOrRule(t *testing.T) {
	type Login struct {
		Username string `validate:"required,email|numeric"`
		Password string `validate:"required"`
	}

	req := Login{
		Username: "test@test.com",
		Password: "",
	}

	err := validate.Struct(req)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func MustEqualsIgnoreCase(field validator.FieldLevel) bool {
	value, _, _, ok := field.GetStructFieldOK2()

	if !ok {
		panic("field not ok")
	}

	firstValue := strings.ToUpper(field.Field().String())
	secondValue := strings.ToUpper(value.String())

	return firstValue == secondValue
}

func TestCrossFieldValidation(t *testing.T) {
	validate.RegisterValidation("field_equals_ignore_case", MustEqualsIgnoreCase)

	type User struct {
		Username string `validate:"required,field_equals_ignore_case=Email|field_equals_ignore_case=Phone"`
		Email    string `validate:"required,email"`
		Phone    string `validate:"required,numeric"`
		Name     string `validate:"required"`
	}

	user := User{
		Username: "test@example.com",
		Email:    "test@example.com",
		Phone:    "123123213",
		Name:     "123213",
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}

type RegisterRequest struct {
	Username string `validate:"required"`
	Email    string `validate:"required,email"`
	Phone    string `validate:"required,numeric"`
	Password string `validate:"required"`
}

func MustValidRegisterSuccess(level validator.StructLevel) {
	registerRequest := level.Current().Interface().(RegisterRequest)
	if registerRequest.Username == registerRequest.Email || registerRequest.Username == registerRequest.Phone {

	} else {
		level.ReportError(registerRequest.Username, "Username", "Username", "username", "")
	}
}

func TestStructLevelValidation(t *testing.T) {
	validate.RegisterStructValidation(MustValidRegisterSuccess, RegisterRequest{})
	req := RegisterRequest{
		Username: "test@test.com",
		Email:    "test@test.com",
		Phone:    "12345244",
		Password: "1asdoa09das",
	}

	err := validate.Struct(req)

	if err != nil {
		fmt.Println(err.Error())
	}
}

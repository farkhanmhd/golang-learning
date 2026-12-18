//go:build ignore

package main

import (
	"errors"
	"fmt"
)

var ErrRecordNotFound = errors.New("record not found")

func FindUser(id string) (string, error) {
	if id != "1" {
		return "", ErrRecordNotFound
	}

	return "Alice", nil
}

func GetUserProfile(id string) error {
	_, err := FindUser(id)

	if err != nil {
		return fmt.Errorf("get profile failed: %w", err)
	}

	return nil
}

type FieldValidationError struct {
	Field, Reason string
}

func (f *FieldValidationError) Error() string {
	return fmt.Sprintf("Field '%s': %s", f.Field, f.Reason)
}

func Validate(age int) error {
	if age < 0 {
		return &FieldValidationError{"age", "must be positive"}
	}

	return nil
}

func ValidateUser(age int) error {
	err := Validate(age)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	return nil
}

type DatabaseError struct {
	Op  string
	Err error
}

func (e *DatabaseError) Error() string {
	return fmt.Sprintf("db op '%s' failed: <%v>", e.Op, e.Err)
}

func (d *DatabaseError) Unwrap() error {
	return d.Err
}

func SaveRecord() error {
	return &DatabaseError{Op: "insert", Err: ErrRecordNotFound}
}

func ValidateForm(name string, age int) error {
	var nameErr, ageErr error

	if name == "" {
		nameErr = &FieldValidationError{
			Field:  "name",
			Reason: "required",
		}
	}

	if age <= 0 {
		ageErr = &FieldValidationError{
			Field:  "age",
			Reason: "Must be positive",
		}
	}

	return errors.Join(nameErr, ageErr)
}

type TemporaryError struct{ Msg string }

func (t *TemporaryError) Error() string {
	return t.Msg
}

func FlakyOperation(attempt int) error {
	if attempt < 2 {
		return &TemporaryError{"Connection timeout"}
	}

	if attempt == 3 {
		return ErrRecordNotFound
	}

	return nil
}

func RunWithRetry() {
	for i := range 5 {
		err := FlakyOperation(i)
		if err != nil {
			if _, ok := errors.AsType[*TemporaryError](err); ok {
				fmt.Println("retrying...")
				continue
			}

			if errors.Is(err, ErrRecordNotFound) {
				fmt.Println("Fatal, stopping")
				break
			}
		}

		fmt.Println("success")
		break
	}
}

func main() {
	// Challenge 1
	user, err := FindUser("2")

	if errors.Is(err, ErrRecordNotFound) {
		fmt.Println("User Not Found")
	} else {
		fmt.Println("User Name is:", user)
	}

	// Challenge 2
	fmt.Println()
	err2 := GetUserProfile("99")
	if err2 != nil {
		fmt.Println("Error:", err2)

		if errors.Is(err2, ErrRecordNotFound) {
			fmt.Println("Matched sentinel: ErrRecordNotFound")
		}
	}

	// Challenge 3
	fmt.Println()
	err3 := ValidateUser(-5)

	if valErr, ok := errors.AsType[*FieldValidationError](err3); ok {
		fmt.Println("Error:", valErr.Error())
		fmt.Printf("Invalid field: %s, Reason: %s\n", valErr.Field, valErr.Reason)
	}

	// Challenge 4
	fmt.Println()
	err4 := SaveRecord()

	if errors.Is(err4, ErrRecordNotFound) {
		fmt.Println(err4.Error())
	} else {
		fmt.Println("Saved")
	}

	// Challenge 5
	fmt.Println()
	err5 := ValidateForm("", 0)

	if err5 != nil {
		fmt.Println(err5.Error())

		if fieldErr, ok := errors.AsType[*FieldValidationError](err5); ok {
			fmt.Println("Found:", fieldErr.Field, "-", fieldErr.Reason)
		}
	}

	// Challenge 6
	fmt.Println()
	RunWithRetry()
}

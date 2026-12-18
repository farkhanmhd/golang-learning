package learn_json

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func encodeJson(data any) {
	bytes, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(bytes))
}

type Address struct {
	Street string
	City   string
}

type Customer struct {
	Name      string
	Age       int
	Hobbies   []string
	Addresses []Address
}

func TestEncode(t *testing.T) {
	encodeJson("Farkhan")
	encodeJson(1)
	encodeJson(true)
	encodeJson([]string{"Never", "Gonna", "Give", "You", "Up"})
	encodeJson(Customer{
		Name:    "Farkhan",
		Age:     19,
		Hobbies: []string{"Never", "Gonna", "Give", "You", "Up"},
		Addresses: []Address{
			{
				Street: "Stamford Bridge",
				City:   "London",
			},
			{
				Street: "Manhattan",
				City:   "New York City",
			},
		},
	})
	encodeJson([]Address{
		{
			Street: "Stamford Bridge",
			City:   "London",
		},
		{
			Street: "Manhattan",
			City:   "New York City",
		},
	})
}

func TestDecode(t *testing.T) {
	jsonStr := `{"Name":"Farkhan","Age":19,"Hobbies":["Never","Gonna","Give","You","Up"],"Addresses":[{"Street":"Stamford Bridge","City":"London"},{"Street":"Manhattan","City":"New York City"}]}`
	jsonBytes := []byte(jsonStr)

	customer := &Customer{}

	err := json.Unmarshal(jsonBytes, customer)

	if err != nil {
		panic(err)
	}

	fmt.Println(customer)
	fmt.Println(customer.Name)
	fmt.Println(customer.Age)
	fmt.Println(customer.Hobbies)
	fmt.Println(customer.Addresses)

	jsonArray := `[{"Street":"Stamford Bridge","City":"London"},{"Street":"Manhattan","City":"New York City"}]`
	jsonArrayBytes := []byte(jsonArray)
	addresses := &[]Address{}

	err = json.Unmarshal(jsonArrayBytes, addresses)
	fmt.Println(addresses)
}

func TestJSONArray(t *testing.T) {
	customer := Customer{
		Name:    "Farkhan",
		Age:     19,
		Hobbies: []string{"Never", "Gonna", "Give", "You", "Up"},
		Addresses: []Address{
			{
				Street: "Stamford Bridge",
				City:   "London",
			},
			{
				Street: "Manhattan",
				City:   "New York City",
			},
		}}
	bytes, _ := json.Marshal(customer)
	fmt.Println(string(bytes))
}

type Product struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	ImageURL string `json:"image_url"`
}

func TestJsonTag(t *testing.T) {
	product := Product{
		Id:       "P001",
		Name:     "Apple Macbook PRO M5",
		ImageURL: "https://example.com/image.jpg",
	}
	bytes, _ := json.Marshal(product)
	fmt.Println(string(bytes))

	jsonString := `{"id":"P001","name":"Apple Macbook PRO M5","image_url":"https://example.com/image.jpg"}`
	jsonBytes := []byte(jsonString)
	decodedProduct := &Product{}
	json.Unmarshal(jsonBytes, decodedProduct)
	fmt.Println(decodedProduct)
}

func TestMapDecode(t *testing.T) {
	jsonString := `{"id":"P001","name":"Apple Macbook PRO M5","image_url":"https://example.com/image.jpg"}`
	jsonBytes := []byte(jsonString)

	var result map[string]any
	json.Unmarshal(jsonBytes, &result)

	fmt.Println(result)
	fmt.Println(result["id"])
	fmt.Println(result["name"])
	fmt.Println(result["image_url"])
}

func TestMapEncode(t *testing.T) {
	productMap := map[string]any{
		"id":        "P001",
		"name":      "Apple Macbook PRO M5",
		"image_url": "https://example.com/image.jpg",
	}
	bytes, _ := json.Marshal(productMap)
	fmt.Println(string(bytes))
}

func TestDecoder(t *testing.T) {
	reader, _ := os.Open("customer.json")
	decoder := json.NewDecoder(reader)

	customer := &Customer{}
	decoder.Decode(customer)
	fmt.Println(customer)
}

func TestEncoder(t *testing.T) {
	writer, _ := os.Create("customer_out.json")
	encoder := json.NewEncoder(writer)

	customer :=
		Customer{
			Name:    "Farkhan",
			Age:     19,
			Hobbies: []string{"Never", "Gonna", "Give", "You", "Up"},
			Addresses: []Address{
				{
					Street: "Stamford Bridge",
					City:   "London",
				},
				{
					Street: "Manhattan",
					City:   "New York City",
				},
			}}

	encoder.Encode(customer)
	fmt.Println(customer)
}

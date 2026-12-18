//go:build ignore

// Disclaimer. My explanation might be wrong or inefficient. Just tell me why its wrong, and how to fix it
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func addKey(m map[string]int, key string, value int) {
	m[key] = value
}

type Product struct {
	Price int
	Stock int
}

type Transaction struct {
	Category string
	Amount   int
}

func groupTransaction(transactions []Transaction) map[string][]int {
	mappedTransactions := make(map[string][]int)

	for _, t := range transactions {
		// this will not cause panic because it will use default value (0) if mappedTransactions[t.Category] not assigned before. and it will not nil since we declare mappedTransactions with make.
		mappedTransactions[t.Category] = append(mappedTransactions[t.Category], t.Amount)
	}

	return mappedTransactions
}

type TransactionSummary struct {
	Average int
	Total   int
}

func getTransactionSummary(groupedTransaction map[string][]int) map[string]TransactionSummary {
	transactionSummary := make(map[string]TransactionSummary)

	for k := range groupedTransaction {
		total := 0
		for _, t := range groupedTransaction[k] {
			total += t
		}

		transactionSummary[k] = TransactionSummary{
			Total:   total,
			Average: total / len(groupedTransaction[k]),
		}
	}

	return transactionSummary
}

type Item struct {
	Key   string
	Value int
}

func sortMapByValueDesc(m map[string]int) []Item {
	items := make([]Item, 0, len(m))

	for k, v := range m {
		items = append(items, Item{Key: k, Value: v})
	}

	n := len(items)
	for range n {
		for j := 0; j < n-1; j++ {
			if items[j].Value < items[j+1].Value {
				items[j], items[j+1] = items[j+1], items[j]
				continue
			}

			if items[j].Value == items[j+1].Value && items[j].Key > items[j+1].Key {
				items[j], items[j+1] = items[j+1], items[j]
			}
		}
	}

	return items
}

func makeKeySlice[V any](m map[string]V) []string {
	items := make([]string, 0, len(m))

	for k := range m {
		items = append(items, k)
	}

	return items
}

func mapKeyDescSlice[V any](m map[string]V) []string {
	items := makeKeySlice(m)

	for range items {
		for j := 0; j < len(items)-1; j++ {
			if items[j] < items[j+1] {
				items[j], items[j+1] = items[j+1], items[j]
			}
		}
	}

	return items
}

func main() {
	fmt.Println("--TASK 1: START--")
	var m1 map[string]int
	m2 := map[string]int{}

	fmt.Println(m1 == nil) // true. nil because its not initialized
	fmt.Println(m2 == nil) // false. the map is not nil because its initialized. therefore its just empty map

	fmt.Println(m1["x"]) // Prints default value (0)
	// m1["x"] = 5          // since m1 is a nil map (not initialized) it cannot assign a value and caused a panic. I comment it intentionally because I want to run the next task.

	m2["x"] = 5
	fmt.Println(m2["x"]) // this is safe because the map is not nil
	fmt.Println("--TASK 1: END--")

	fmt.Println("--TASK 2: START--")
	scores := map[string]int{"Farkhan": 90, "Eric": 0}

	ericScore, ok := scores["Eric"]
	fmt.Println(ericScore, ok) // 0 true. true because its initialized

	budiScore, budiOk := scores["Budi"]
	fmt.Println(budiScore, budiOk) // 0 false. false because Budi was never initialized
	fmt.Println("--TASK 2: END--")

	fmt.Println("--TASK 3: START--")

	ranks := map[string]int{"Farkhan": 1, "Eric": 2}
	addKey(ranks, "Chris", 3)

	fmt.Println(ranks) // the key is added. map is internally a pointer. in this case golang creates a copy of the map's pointer and thats why it updates the original variable

	fmt.Println("--TASK 3: END--")
	fmt.Println("--TASK 4: START--")
	inventories := map[string]int{
		"apple":      5,
		"banana":     3,
		"cherry":     8,
		"date":       2,
		"elderberry": 6,
	}

	fmt.Println("Unsorted result:")
	for k := range inventories {
		fmt.Printf("%s: %d\n", k, inventories[k])
	}
	// Explanation: Go Maps do not maintain order because they are implemented as hash tables, not ordered trees. Go maps use bucket-based hash tables to guaranteed O(1)

	sortedInventoryKeys := slices.Sorted(maps.Keys(inventories))

	fmt.Println("Sorted result")
	for _, key := range sortedInventoryKeys {
		fmt.Printf("%s: %d\n", key, inventories[key])
	}

	fmt.Println("--TASK 4: END--")

	fmt.Println("--TASK 5: START--")

	catalogs1 := map[string]Product{
		"Apple": {
			Price: 10,
			Stock: 5,
		},
		"Orange": {
			Price: 8,
			Stock: 10,
		},
		"Watermelon": {
			Price: 8,
			Stock: 10,
		},
	}

	// If we're not using pointer as value on the map, we have to update it like this. Because when we do catalogs1["Apple"], GO returns a copy of Product and Not a reference to the struct
	catalogs1["Apple"] = Product{
		Price: 999,
		Stock: 10,
	}

	fmt.Println(catalogs1)

	catalogs2 := map[string]*Product{
		"Apple": {
			Price: 10,
			Stock: 5,
		},
		"Orange": {
			Price: 8,
			Stock: 10,
		},
		"Watermelon": {
			Price: 8,
			Stock: 10,
		},
	}

	// here we access the struct through pointer (*Product). this way we can assign the struct value directly
	catalogs2["Apple"].Price = 999
	catalogs2["Orange"].Stock = 9

	for k, v := range catalogs2 {
		fmt.Printf("%s: %+v\n", k, *v)
	}

	fmt.Println("--TASK 5: END--")
	fmt.Println("--TASK 6: START--")

	transactions := []Transaction{
		{"Food", 50},
		{"Transport", 20},
		{"Entertainment", 100},
		{"Transport", 15},
		{"Food", 25},
	}

	groupedTransaction := groupTransaction(transactions)

	transactionSummary := getTransactionSummary(groupedTransaction)

	sortedTransactionKeys := slices.Sorted(maps.Keys(transactionSummary))

	for _, key := range sortedTransactionKeys {
		fmt.Printf("%s: %+v\n", key, transactionSummary[key])
	}

	fmt.Println("--TASK 6: END--")
	fmt.Println("--TASK 7: START--")

	sentence := "the quick brown fox jumps over the lazy dog the fox runs"
	words := strings.Split(sentence, " ")

	mappedWords := make(map[string]int)

	for _, word := range words {
		mappedWords[word]++
	}

	descSortedWords := sortMapByValueDesc(mappedWords)

	mostFrequentWord := descSortedWords[0]
	fmt.Printf("Most frequent word is `%s` %d times\n", mostFrequentWord.Key, mostFrequentWord.Value)

	for _, v := range descSortedWords {
		fmt.Printf("%s: %d\n", v.Key, v.Value)
	}

	fmt.Println("--TASK 7: END--")
}

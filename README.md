# Slices

This package provides methods for working with slices.

## AllAreEmptyOrHaveValues 

AllAreEmptyOrHaveValues checks if all values in a slice are empty or contain any non-whitespace characters. In the below example, we want to validate that either both configuration values are empty, or both have values. One configuration value cannot be empty.

```go
// Example 1: certFile is empty, keyFile is not. This is invalid.
certFile := ""
keyFile := "key.pem"
isValid := slices.AllAreEmptyOrHaveValues(certFile, keyFile)
// isValid == false

// Example 2: certFile is not empty, keyFile is. This is invalid.
certFile := "cert.pem"
keyFile := ""
isValid := slices.AllAreEmptyOrHaveValues(certFile, keyFile)
// isValid == false

// Example 3: certFile is empty, keyFile is empty. This is valid.
certFile := ""
keyFile := ""
isValid := slices.AllAreEmptyOrHaveValues(certFile, keyFile)
// isValid == true

// Example 4: Both are not empty. This is valid.
certFile := "cert.pem"
keyFile := "key.pem"
isValid := slices.AllAreEmptyOrHaveValues(certFile, keyFile)
// isValid == true
```

## BreakIntoGroups

A method to break a slice of items into groups, or an "array of arrays". For example, if you have a slice of strings with 100 items, you can use this method to break that into arrays of 10, resulting in an array of 10 items, each item an array of 10 items.

```go
input := []string{1, 2, 3, 4, 5, 6}
chunks := slices.BreakIntoGroups(input, 2)

// Result:
// [][]string{
//   []string{1, 2},
//   []string{3, 4},
//   []string{5, 6},
// }
```

## Contains

Contains is just a wrapper around `slices.Contains` in the Go standard library. This is here so you don't have to have an aliased import for the slices package.

## Convert

A method to convert a slice of one type to another. This is useful in cases where you get data in one format and need it in another format.

```go
type Person struct {
	Name string
	Age  int
}

type SimplePerson struct {
	FullName string
}

input := []Person{
	{Name: "Alice", Age: 30},
	{Name: "Bob", Age: 25},
	{Name: "Charlie", Age: 35},
}

result := slices.Convert(input, func(p Person) SimplePerson {
	return SimplePerson{
		FullName: p.Name + " (" + strconv.Itoa(p.Age) + ")",
	}
})

// Result:
// []SimplePerson{
//   { FullName: "Alice (30)" },
//   { FullName: "Bob (25)" },
//   { FullName: "Charlie (35)" },
// }
```

## Filter

Filter takes a slice of items, calling a filter function for each item, and keeps those that return true. If the filter function returns false, them item is excluded from the resulting slice.

```go
input := []string{"Adam", "Testing", "Bob"}
filtered := slices.Filter(input, func(item string) []string {
  if strings.Contains(item, "dam") {
    return true
  }
  
  return false
})

// filtered == []string{"Adam"}
```

## FilterAndMap

FilterAndMap takes a slice of items, calling a function for each item, keeping and transforming those items that return true. This combines filtering and mapping in a single operation.

```go
input := []int{1, 2, 3, 4, 5, 6}
result := slices.FilterAndMap(input, func(item int) (string, bool) {
  if item%2 == 0 {
    return strconv.Itoa(item * 10), true
  }
  return "", false
})

// Result: []string{"20", "40", "60"}
```

The is also a `FilterAndMapWithIndex` function where the callback function accepts a second argument `index int`.

## Find

Find searches a slice for the first item that matches the result of a predicate function. If the function returns true the item is returned. If no item is found then either nil or the type's default value is returned.

```go
input := []int{1, 5, 6, 10}
result := slices.Find(input, func(item int) bool {
  if item == 10 {
    return true
  }

  return false
})

// result == 10
```

There is also a `FindWithIndex` function that returns both the found item and it's index.

## Map

Map takes a slice of items (of type T) and function that returns a slice of type R. This is used when you want to transform a slice of items into something else.

```go
type Person struct {
  ID   int
  Name string
  Age  int
}

input := []Person{
  {ID: 1, Name: "Bob", Age: 25},
  {ID: 2, Name: "Tina", Age: 26},
  {ID: 3, Name: "Roger", Age: 35},
}

linksToPeople := slices.Map(input, func(input Person) []string {
  return fmt.Sprintf(`<a href="/person/%d">%s</a>`, input.ID, input.Name)
})

// Result is:
// []string{
//   `<a href="/person/1">Bob</a>`,
//   `<a href="/person/2">Tina</a>`,
//   `<a href="/person/3">Roger</a>`,
// }
```

There is also `MapWithIndex` where the callback function takes a second argument `index int`.

## Merge

Merge takes two slices, combines their unique values, and returns a new slice.

```go
sliceA := []string{"A", "B", "D"}
sliceB := []string{"B", "E", "F"}

want := []string{"A", "B", "D", "E", "F"}
got := slices.Merge(sliceA, sliceB)

// Result: []string{"A", "B", "D", "E", "F"}
```

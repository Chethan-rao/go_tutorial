package main

// "fmt"
// 	"strings"

func main() {
	// var intNum int8 = 100
	// fmt.Println(intNum)

	// var floatNum float32 = 10.1
	// fmt.Println(floatNum)

	// var boolNum bool = true
	// fmt.Println(boolNum)

	// var byteNum byte = 'A'
	// fmt.Println(byteNum)

	// Type conversion
	// var intNum2 int = 10
	// var floatNum2 float32 = 10.1
	// var result = float32(intNum2) + floatNum2
	// fmt.Println(result)

	// var stringNum string = "Hello"
	// fmt.Println(stringNum)

	// var myString string = "Hello" + " " + "World"
	// fmt.Println(myString)

	// var myString2 string = fmt.Sprintf("Hello %s", "World")
	// fmt.Println(myString2)

	// var myString3 string = "Hello"
	// fmt.Println(len(myString3))

	// Characters (Rune)
	// var myChar rune = 'A'
	// fmt.Println(myChar) // 65

	// // Constants
	// const myConst int = 10
	// fmt.Println(myConst)

	// Default values
	// var myInt int
	// var myFloat float32
	// var myString string
	// var myBool bool
	// fmt.Printf("myInt: %d, myFloat: %f, myString: %s, myBool: %t", myInt, myFloat, myString, myBool)

	// Type inference
	// var myInt2 = 10
	// var myFloat2 = 10.1
	// var myString2 = "Hello"
	// var myBool2 = true
	// fmt.Printf("myInt2: %d, myFloat2: %f, myString2: %s, myBool2: %t", myInt2, myFloat2, myString2, myBool2)

	// short declaration
	// myInt3 := 10
	// myFloat3 := 10.1
	// myString3 := "Hello"
	// myBool3 := true
	// fmt.Printf("myInt3: %d, myFloat3: %f, myString3: %s, myBool3: %t", myInt3, myFloat3, myString3, myBool3)

	// multiple variables
	// a, b := 10, 20
	// fmt.Println(a, b)

	// Function with return values and error
	// var result, reminder, err = intDivision(11, 0);
	// if (err != nil) {
	// 	fmt.Println(err.Error())
	// }
	// fmt.Println(result, reminder, err)

	// Arrays
	// var myArray []int = []int{1, 2, 3}
	// fmt.Println(myArray)

	// var myArray2 = [3]int{1, 2, 3}
	// fmt.Println(myArray2)

	// var myArray3 []int
	// myArray3 = append(myArray3, 1) // append is a built-in function in Go. Creates a new array and returns it.
	// fmt.Println(myArray3)

	// Maps
	// var myMap map[string]int = make(map[string]int)
	// myMap["apple"] = 1
	// myMap["banana"] = 2
	// myMap["cherry"] = 3
	// fmt.Println(myMap)

	// delete(myMap, "apple")
	// fmt.Println(myMap)

	// // alternative way to declare a map
	// var myMap2 map[string]int = map[string]int{
	// 	"apple": 1,
	// 	"banana": 2,
	// 	"cherry": 3,
	// }
	// fmt.Println(myMap2)

	// // If key is not present in the map, it returns the zero value of the type.
	// var value, ok1 = myMap2["apple"]
	// fmt.Println(value, ok1)

	// // If key is not present in the map, it also returns the status of the key.
	// var value2, ok2 = myMap2["apple2"]
	// fmt.Println(value2, ok2)

	// Loops
	// for i := 0; i < 3; i++ {
	// 	fmt.Println(i)
	// }

	// for key, value := range myMap2 {
	// 	fmt.Println(key, value)
	// }

	// String Builder
	// var sb strings.Builder
	// sb.WriteString("Hello")
	// sb.WriteString(" ")
	// sb.WriteString("World")
	// fmt.Println(sb.String())
}

// func intDivision(a int, b int) (int, int, error) {
// 	var err error; // error is a built-in type in Go. By default it is nil.
// 	if (b == 0) {
// 		err = errors.New("division by zero")
// 		return 0, 0, err
// 	}
// 	var quotient int = a/b;
// 	var reminder int = a%b;
// 	return quotient, reminder, err
// }

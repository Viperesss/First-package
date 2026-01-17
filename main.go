package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/Viperesss/myproject/mathutils"
)

func main() {
	fmt.Print("Введите два числа для операций: ")
	input, err := stringReader()
	if err != nil {
		log.Fatal(err)
	}

	numbers := strings.Split(input, " ")

	if len(numbers) != 2 {
		fmt.Println("Ошибка, нужно ввести два числа")
		return
	}

	num1, err := strconv.Atoi(numbers[0])
	if err != nil {
		log.Fatal(err)
	}
	num2, err := strconv.Atoi(numbers[1])
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("Введите число для проверки на четность: ")
	input, err = stringReader()
	if err != nil {
		log.Fatal(err)
	}

	number, err := strconv.Atoi(input)
	if err != nil {
		log.Fatal(err)
	}

	result := mathutils.Sum(num1, num2)
	fmt.Printf("Результат сложения %v и %v = %v\n", num1, num2, result)
	result = mathutils.Diff(num1, num2)
	fmt.Printf("Результат разности %v и %v = %v\n", num1, num2, result)
	result = mathutils.Mul(num1, num2)
	fmt.Printf("Результат умножения %v на %v = %v\n", num1, num2, result)

	fmt.Printf("Четное ли число %v? Ответ: %t", number, mathutils.IsEven(number))
}

func stringReader() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	input = strings.TrimSpace(input)
	return input, nil
}

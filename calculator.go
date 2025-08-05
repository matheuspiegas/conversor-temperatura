package main

import (
	"fmt"
	"math"
)

func convertValue() {
	var option string

	for {
		fmt.Println("\nPara qual valor você deseja converter?\n1-Celsius\n2-Fahrenheit\n3-Kelvin\n4-Sair")

		fmt.Scan(&option)
		switch option {
		case "1":
			convertCelsius()

		case "2":
			convertFahrenheit()

		case "3":
			convertKelvin()
		case "4":
			fmt.Println("Saindo...")
			return
		default:
			fmt.Println("Escolha uma das opções disponíveis")
			continue
		}
	}
}

func convertCelsius() {
	var unity string
	fmt.Println("\nQual é a unidade original?\n1-Kelvin\n2-Fahrenheit\n3-Voltar")
	fmt.Scan(&unity)
	for {
		if unity == "1" {
			value := readValue()
			convertedValue := kelvinToCelsius(value)
			fmt.Printf("O valor convertido é %.2f°C\n", math.Round(convertedValue))
			break
		} else if unity == "2" {
			value := readValue()
			convertedValue := fahrenheitToCelsius(value)
			fmt.Printf("O valor convertido é %.2f°C", math.Round(convertedValue))
			break
		} else if unity == "3" {
			break
		} else {
			fmt.Println("Escolha uma das opções acima.")
			fmt.Println("Qual é a unidade original?\n1-Kelvin\n2-Fahrenheit\n3-Voltar")
			fmt.Scan(&unity)
			continue
		}
	}
}

func convertFahrenheit() {
	var unity string
	fmt.Println("\nQual é a unidade original?\n1-Kelvin\n2-Celsius\n3-Voltar")
	fmt.Scan(&unity)
	for {
		if unity == "1" {
			value := readValue()
			convertedValue := kelvinToFahrenheit(value)
			fmt.Printf("O valor convertido é %f°F", math.Round(convertedValue))
		} else if unity == "2" {
			value := readValue()
			convertedValue := celsiusToFahrenheit(value)
			fmt.Printf("O valor convertido é %f°F", math.Round(convertedValue))
		} else if unity == "3" {
			break
		} else {
			fmt.Println("Escolha uma das opções acima.")
			fmt.Println("Qual é a unidade original?\n1-Kelvin\n2-Celsius\n3-Voltar")
			fmt.Scan(&unity)
			continue
		}
	}
}

func convertKelvin() {
	var unity string
	fmt.Println("\nQual é a unidade original?\n1-Fahrenheit\n2-Celsius\n3-Voltar")
	fmt.Scan(&unity)
	for {
		if unity == "1" {
			value := readValue()
			convertedValue := fahrenheitToKelvin(value)
			fmt.Printf("O valor convertido é %fK", math.Round(convertedValue))

		} else if unity == "2" {
			value := readValue()
			convertedValue := celsiusToKelvin(value)
			fmt.Printf("O valor convertido é %f°K", math.Round(convertedValue))
		} else if unity == "3" {
			break
		} else {
			fmt.Println("Escolha uma das opções acima.")
			fmt.Println("Qual é a unidade original?\n1-Fahrenheit\n2-Celsius\n3-Voltar")
			fmt.Scan(&unity)
			continue
		}
	}
}

func readValue() float64 {
	var v float64
	fmt.Println("Qual é o valor?")
	fmt.Scan(&v)
	return v
}

func kelvinToCelsius(v float64) float64 {
	return v - 273.15
}
func fahrenheitToCelsius(v float64) float64 {
	return (v - 32) * 5 / 9
}

func kelvinToFahrenheit(v float64) float64 {
	c := v - 273.15
	f := (c * 9 / 5) + 32
	return f
}
func celsiusToFahrenheit(v float64) float64 {
	f := (v * 9 / 5) + 32
	return f
}
func fahrenheitToKelvin(v float64) float64 {
	return (v-32)*5/9 + 273.15
}
func celsiusToKelvin(v float64) float64 {
	return v + 273.15
}

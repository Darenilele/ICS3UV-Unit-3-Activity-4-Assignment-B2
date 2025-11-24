/**
 * @author Daren Ileleji
 * @versopn 1.0.0
 * @date 2025-11-20
 * @fileoverview This program will demonstrate if statements 
 */

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Variables
	basePrice := 25000.0
	total := 0.0
	answer := ""

	reader := bufio.NewReader(os.Stdin)

	// INPUT
	fmt.Println("Here is the base price of the car", basePrice)

	fmt.Print("Would you like to add floor mats? ")
	answer, _ = reader.ReadString('\n')
	answer = strings.TrimSpace(answer)

	// PROCESSING
	if answer == "yes" || answer == "Yes" {
		total += 500
		fmt.Println("+$500")
	} else if answer == "no" || answer == "No" {
		fmt.Println("Okay, no floor mats.")
	}

	fmt.Print("Would you like to add a navigation system? ")
	answer, _ = reader.ReadString('\n')
	answer = strings.TrimSpace(answer)
	if answer == "yes" || answer == "Yes" {
		total += 1000
		fmt.Println("+$1000")
	} else if answer == "no" || answer == "No" {
		fmt.Println("Okay, no navigation system.")
	}

	fmt.Print("Would you like heated leather seats? ")
	answer, _ = reader.ReadString('\n')
	answer = strings.TrimSpace(answer)
	if answer == "yes" || answer == "Yes" {
		total += 500
		fmt.Println("+$500")
	} else if answer == "no" || answer == "No" {
		fmt.Println("Okay, no heated leather seats.")
	}

	fmt.Print("Would you like an extended 5 year warranty? ")
	answer, _ = reader.ReadString('\n')
	answer = strings.TrimSpace(answer)
	if answer == "yes" || answer == "Yes" {
		total += 2500
		fmt.Println("+$2500")
	} else if answer == "no" || answer == "No" {
		fmt.Println("Okay, no extended warranty.")
	}

	fmt.Printf("Your total will be $%.2f\n", (basePrice+total)*1.13)
	fmt.Println("\nDone.")
}

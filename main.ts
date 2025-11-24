/**
 * @author Daren Ileleji
 * @versopn 1.0.0
 * @date 2025-11-20
 * @fileoverview This program will demonstrate if statements 
 */

// Variables 
let basePrice: number = 25000;
let total: number = 0;
let answer: string = "";

// INPUT
console.log("Here is the base price of the car " + basePrice)
answer = prompt("Would you like to add floor mats?") || "";

// PROCESSING
if (answer == "yes" || answer == "Yes") {
  total += 500
  console.log("+$500")
} else if (answer == "no" || answer == "No") {
  console.log("Okay, no floor mats.")
}

answer = prompt("Would you like to add a navagation system?") || "";
if (answer == "yes" || answer == "Yes") {
  total += 1000
  console.log("+$1000")
} else if (answer == "no" || answer == "No") {
  console.log("OKay, no navigation system.")
}

answer = prompt("Would you like to add heated leather seats?") || "";
if (answer == "yes" || answer == "Yes") {
  total += 500
  console.log("+$500")
} else if (answer == "no" || answer == "No") {
  console.log("OKay, no heated leather seats system.")
}

answer = prompt("Would you like an extended 5 year waranty ?") || "";
if (answer == "yes" || answer == "Yes") {
  total += 2500
  console.log("+$2500")
} else if (answer == "no" || answer == "No") {
  console.log("OKay, no extended waranty.")
}

console.log("Your total will be $" + ((basePrice + total) * 1.13))
console.log("\nDone.")
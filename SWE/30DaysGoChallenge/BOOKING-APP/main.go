/* Exercise 1: Modify the program to print three separate lines:
package main

import "fmt"

func main() {
   fmt.Println("Your Name: Samuel Nartey")
   fmt.Println("current Role: DevOps Engineer")
   fmt.Println("Number of servers or cloud resources currently managed: 10")
} 

/*
E2xercise 1: Modify the program to print three separate lines:	

package main

import "fmt"

func main() {
  var serverHostname string = "ec2"
  var portNumber int = 88
  var isRunning bool = false
  var memoryUsage float64 = 80.0


  fmt.Println("Hostname:", serverHostname)  
  fmt.Println("Port:", portNumber)
  fmt.Println("Running:", isRunning)
  fmt.Println("Memory usage:", memoryUsage)
}
*/
// Exercise 3 : Write a program that declares four variables describing a server you manage (or an imaginary one):
package main

import "fmt"

func main() {
   name := "Samuel Nartey"
   role := "DevOps Engineer"
   ServerCount := 3
   const AWSRegion = "eu-west-1"
   const VersionNumber = 2.0

   fmt.Println("Name:", name)
   fmt.Println("Role:", role)
   fmt.Println("Server Count:", ServerCount)
   fmt.Println("Region:", AWSRegion)
   fmt.Println("version number:", VersionNumber)
}
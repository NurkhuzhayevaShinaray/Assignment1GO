package Employee

import "fmt"

type Employee interface {
	CalculateSalary() float64
	CalculateBonus() float64
	GetWorkHours() int
}

type FullTime struct {
	monthlySalary float64
	bonusRate     float64
}
type PartTime struct {
	hourlyRate  float64
	hoursWorked int
}
type Contractor struct {
	projectRate       float64
	projectsCompleted int
}
type Intern struct {
	dailyRate  float64
	daysWorked int
}

func (full FullTime) CalculateSalary() float64 {
	return full.monthlySalary + full.CalculateBonus()
}
func (full FullTime) GetWorkHours() int {
	return 170
}
func (full FullTime) CalculateBonus() float64 {
	return full.bonusRate * full.monthlySalary
}

func (part PartTime) CalculateSalary() float64 {
	return (part.hourlyRate * float64(part.hoursWorked)) + part.CalculateBonus()
}
func (part PartTime) GetWorkHours() int {
	return part.hoursWorked
}
func (part PartTime) CalculateBonus() float64 {
	base := part.hourlyRate * float64(part.hoursWorked)
	if part.hoursWorked > 80 {
		return base * 0.05
	}
	return 0
}

func (c Contractor) CalculateSalary() float64 {
	return (c.projectRate * float64(c.projectsCompleted)) + c.CalculateBonus()
}
func (c Contractor) GetWorkHours() int {
	return c.projectsCompleted * 40
}
func (c Contractor) CalculateBonus() float64 {
	if c.projectsCompleted >= 5 {
		return 20000
	}
	return 0
}

func (i Intern) CalculateSalary() float64 {
	return (i.dailyRate * float64(i.daysWorked)) + i.CalculateBonus()
}
func (i Intern) GetWorkHours() int {
	return i.daysWorked * 8
}
func (i Intern) CalculateBonus() float64 {
	if i.daysWorked >= 20 {
		return i.dailyRate * 2
	}
	return 0
}

func getBonus(emp Employee) float64 {
	switch bonus := emp.(type) {
	case FullTime:
		return bonus.CalculateBonus()
	case PartTime:
		return bonus.CalculateBonus()
	case Contractor:
		return bonus.CalculateBonus()
	case Intern:
		return bonus.CalculateBonus()
	default:
		return 0
	}
}

func getType(emp Employee) string {
	switch emp.(type) {
	case FullTime:
		return "FullTime employee"
	case PartTime:
		return "PartTime employee"
	case Contractor:
		return "Contractor"
	case Intern:
		return "Intern"
	default:
		return "unknown employee "
	}
}

func RunEmployee() {
	employees := make([]Employee, 0)

	for {
		fmt.Println("\nEmployee")
		fmt.Println("1.Fulltime")
		fmt.Println("2.PartTime")
		fmt.Println("3.Contractor")
		fmt.Println("4.Intern")
		fmt.Println("5.Show all employees")
		fmt.Println("0.Back")
		fmt.Print("Choose: ")

		var input int
		fmt.Scan(&input)

		switch input {
		case 0:
			return

		case 1:
			var salary, rate float64
			fmt.Println("mothly salary: ")
			fmt.Scan(&salary)
			fmt.Println("bonus rate: ")
			fmt.Scan(&rate)

			emp := FullTime{monthlySalary: salary, bonusRate: rate}
			employees = append(employees, emp)
			printOne(emp)

		case 2:
			var hourlyRate float64
			var hours int
			fmt.Println("hourly rate: ")
			fmt.Scan(&hourlyRate)
			fmt.Println("hours worked: ")
			fmt.Scan(&hours)

			emp := PartTime{hourlyRate: hourlyRate, hoursWorked: hours}
			employees = append(employees, emp)
			printOne(emp)

		case 3:
			var projectRate float64
			var projectsCompleted int
			fmt.Println("project rate: ")
			fmt.Scan(&projectRate)
			fmt.Println("projects completed: ")
			fmt.Scan(&projectsCompleted)

			emp := Contractor{projectRate: projectRate, projectsCompleted: projectsCompleted}
			employees = append(employees, emp)
			printOne(emp)

		case 4:
			var dailyRate float64
			var days int
			fmt.Println("daily rate: ")
			fmt.Scan(&dailyRate)
			fmt.Println("days worked: ")
			fmt.Scan(&days)

			emp := Intern{dailyRate: dailyRate, daysWorked: days}
			employees = append(employees, emp)
			printOne(emp)

		case 5:
			if len(employees) == 0 {
				fmt.Println("Employee report is empty")
			}

			for i, emp := range employees {
				fmt.Println("Employee ", i+1, " Type: ", getType(emp))
				fmt.Println("Employee work hours", emp.GetWorkHours())
				fmt.Println("Employee's bonus", getBonus(emp))
				fmt.Println("Employee's total salary ", emp.CalculateSalary())
				fmt.Println()
			}

		default:
			fmt.Println("invalid input")
		}
	}
}

func printOne(emp Employee) {
	defer fmt.Println("Total salary:", emp.CalculateSalary())
	defer fmt.Println("Bonus:", getBonus(emp))
	defer fmt.Println("Work hours:", emp.GetWorkHours())
	fmt.Println("\nAdded:", getType(emp))
}

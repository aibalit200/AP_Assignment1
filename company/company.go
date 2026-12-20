package company

import (
	"errors"
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	Id            uint64
	Name          string
	MonthlySalary float64
	TotalPay      float64
}

func (e FullTimeEmployee) GetDetails() string {
	TotalPay := e.MonthlySalary * 12
	return fmt.Sprintf("Full-Time Employee: ID: %v, Name: %v, Monthly Salary: %v, Total Pay: %v", e.Id, e.Name, e.MonthlySalary, TotalPay)
}

type PartTimeEmployee struct {
	Id          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	TotalPay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("Part-Time Employee: ID: %v, Name: %v, Hourly Rate: %v, Hours Worked: %v, Total Pay: %v", e.Id, e.Name, e.HourlyRate, e.HoursWorked, TotalPay)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return errors.New("employee already exists")
	}
	c.employees[id] = e
	return nil
}

func (c *Company) RemoveEmployee(id uint64) error {
	if _, exists := c.employees[id]; !exists {
		return errors.New("employee does not exist")
	}
	delete(c.employees, id)
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func CompanyMenu() {
	company := NewCompany()
	for {
		fmt.Println("\nCompany Menu: \n1.Add Employee; \n2.Remove Employee; \n3.List Employees; \n0.Exit.")
		var input int
		fmt.Print("Enter your choice: ")
		if _, err := fmt.Scanln(&input); err != nil {
			fmt.Println("Invalid input")
			var clear string
			fmt.Scanln(&clear)
			continue
		}
		switch input {
		case 1:
			var id uint64
			var name string
			var fullTime int
			fmt.Print("Enter Employee ID: ")
			if _, err := fmt.Scanln(&id); err != nil {
				fmt.Println("Invalid ID")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			fmt.Print("Enter Employee Name: ")
			if _, err := fmt.Scanln(&name); err != nil {
				fmt.Println("Invalid name")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			for {
				fmt.Print("Enter if the employee is full-time (1-yes, 0-no): ")
				if _, err := fmt.Scanln(&fullTime); err != nil {
					fmt.Println("Invalid input")
					var clear string
					fmt.Scanln(&clear)
					continue
				}
				if fullTime == 0 || fullTime == 1 {
					break
				}
				fmt.Println("pls enter 0 or 1 only")
			} // i asked ai how to handle things like this
			if fullTime == 1 {
				var monthlySalary float64
				fmt.Print("Enter Monthly Salary: ")
				if _, err := fmt.Scanln(&monthlySalary); err != nil {
					fmt.Println("Invalid salary")
					var clear string
					fmt.Scanln(&clear)
					continue
				}
				employee := FullTimeEmployee{Id: id, Name: name, MonthlySalary: monthlySalary}
				err := company.AddEmployee(id, employee)
				if err != nil {
					fmt.Println("Error:", err)
				}
			} else {
				var hourlyRate, hoursWorked float64
				fmt.Print("Enter Hourly Rate: ")
				if _, err := fmt.Scanln(&hourlyRate); err != nil {
					fmt.Println("Invalid hourly rate")
					var clear string
					fmt.Scanln(&clear)
					continue
				}
				fmt.Print("Enter Hours Worked: ")
				if _, err := fmt.Scanln(&hoursWorked); err != nil {
					fmt.Println("Invalid hours worked")
					continue
				}
				employee := PartTimeEmployee{Id: id, Name: name, HourlyRate: hourlyRate, HoursWorked: hoursWorked}
				err := company.AddEmployee(id, employee)
				if err != nil {
					fmt.Println("Error:", err)
				}
			}
		case 2:
			var id uint64
			fmt.Print("Enter Employee ID to remove: ")
			if _, err := fmt.Scanln(&id); err != nil {
				fmt.Println("Invalid ID")
				continue
			}
			err := company.RemoveEmployee(id)
			if err != nil {
				fmt.Println("Error:", err)
			}
		case 3:
			company.ListEmployees()
		case 0:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid input")
		}
	}
}

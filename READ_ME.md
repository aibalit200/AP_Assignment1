```markdown
# AP Assignment 1 - Go Basics

## How to run
1. Open your terminal in the `AP_Assignment1` folder.
2. Make sure Go is installed on your machine.
3. Run the program with:
   ```
   go run .
   ```
4. Follow the main menu to choose which exercise to run.

---

## Sample Sessions

### 1. Library
```text
Main menu:
1.Library;
2.Shapes;
3.Company;
4.Bank;
0.Exit.
> 1

Library Menu:
1.Add Book;
2.Borrow Book;
3.Return Book;
4.List Available Books;
0.Exit.
> 1
Enter book ID:
B1
Enter book title(without spaces pls):
Hobbit
Enter book author(without spaces pls):
Tolkien
Book added
> 2
Enter book ID to borrow:
B1
Book borrowed
> 4
ID: B1 Title: Hobbit Author: Tolkien
> 3
Enter book ID to return:
B1
Book returned
> 0
Exiting...
```

### 2. Shapes
```text
Main menu:
1.Library;
2.Shapes;
3.Company;
4.Bank;
0.Exit.
> 2

Shape menu:
shapes.Rectangle area: 12.00 perimeter: 14.00
shapes.Circle area: 3.14 perimeter: 6.28
shapes.Square area: 4.00 perimeter: 8.00
shapes.Triangle area: 6.00 perimeter: 12.00
```

### 3. Company
```text
Main menu:
1.Library;
2.Shapes;
3.Company;
4.Bank;
0.Exit.
> 3

Company Menu:
1.Add Employee;
2.Remove Employee;
3.List Employees;
0.Exit.
Enter your choice: 1
Enter Employee ID: 1
Enter Employee Name: Alice
Enter if the employee is full-time (1-yes, 0-no): 1
Enter Monthly Salary: 5000
Enter your choice: 1
Enter Employee ID: 2
Enter Employee Name: Bob
Enter if the employee is full-time (1-yes, 0-no): 0
Enter Hourly Rate: 20
Enter Hours Worked: 40
Enter your choice: 3
Full-Time Employee: ID: 1, Name: Alice, Monthly Salary: 5000
Part-Time Employee: ID: 2, Name: Bob, Hourly Rate: 20, Hours Worked: 40
Enter your choice: 0
Exiting...
```

### 4. Bank
```text
Main menu:
1.Library;
2.Shapes;
3.Company;
4.Bank;
0.Exit.
> 4

Bank Menu:
1.Deposit;
2.Withdraw;
3.Get Balance;
4.Print History;
0.Exit.
> 1
Enter deposit amount: 500
> 1
Enter deposit amount: 200
> 3
Current balance: 700
> 2
Enter withdrawal amount: 100
> 3
Current balance: 600
> 4
Number: 1 Transaction ID: Deposit Amount: 500
Number: 2 Transaction ID: Deposit Amount: 200
Number: 3 Transaction ID: Withdraw Amount: 100
> 0
```

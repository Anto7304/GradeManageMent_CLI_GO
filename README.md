# 1. Navigate to your project
cd ~/Desktop/no_tutorial/phaseo/Student_Grade_Management_system

# 2. Build the program
go build -o grade

# 3. Now test all commands
./grade student add "John Doe" "8A"
./grade student add "Jane Smith" "8A"
./grade student list
./grade subject add "Mathematics"
./grade subject add "English"
./grade grade add 1 1 85 100
./grade report student 1
./grade help
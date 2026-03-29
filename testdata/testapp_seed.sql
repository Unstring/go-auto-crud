INSERT INTO departments (name, code) VALUES
('Engineering','ENG'),('Marketing','MKT'),('Finance','FIN'),
('HR','HR'),('Operations','OPS');

INSERT INTO employees (department_id, name, email, salary, hired_on) VALUES
(1,'Alice Smith','alice@test.com',95000,'2020-01-15'),
(1,'Bob Jones','bob@test.com',88000,'2021-03-01'),
(2,'Carol White','carol@test.com',72000,'2019-06-10'),
(3,'Dave Brown','dave@test.com',105000,'2018-09-20'),
(4,'Eve Davis','eve@test.com',68000,'2022-02-14'),
(1,'Frank Lee','frank@test.com',91000,'2020-11-05'),
(2,'Grace Kim','grace@test.com',75000,'2021-07-22'),
(5,'Henry Park','henry@test.com',82000,'2019-12-01');

INSERT INTO projects (name, description, status, budget) VALUES
('Alpha','Core platform rebuild','active',500000),
('Beta','Mobile app launch','active',200000),
('Gamma','Data pipeline','completed',150000),
('Delta','Customer portal','planning',300000);

INSERT INTO project_members (project_id, employee_id, role) VALUES
(1,1,'Lead'),(1,2,'Developer'),(1,6,'Developer'),
(2,3,'Lead'),(2,7,'Designer'),
(3,4,'Lead'),(3,1,'Analyst'),
(4,5,'Coordinator');

INSERT INTO tasks (project_id, assigned_to, title, status, due_date) VALUES
(1,1,'Setup CI/CD','done','2024-01-31'),
(1,2,'Build API','in_progress','2024-03-15'),
(1,6,'Write tests','todo','2024-04-01'),
(2,3,'Design mockups','done','2024-02-28'),
(2,7,'Implement UI','in_progress','2024-04-30'),
(3,4,'ETL pipeline','done','2024-01-15'),
(4,5,'Requirements doc','todo','2024-05-01');

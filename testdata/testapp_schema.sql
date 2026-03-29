-- test_app: a small standalone database for intensive testing
-- Tests: auto-creation of auth+activity DBs, admin login, sync, schema changes

CREATE TABLE IF NOT EXISTS departments (
    id   INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(10)  NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS employees (
    id            INT AUTO_INCREMENT PRIMARY KEY,
    department_id INT NOT NULL,
    name          VARCHAR(150) NOT NULL,
    email         VARCHAR(150) NOT NULL UNIQUE,
    salary        DECIMAL(10,2),
    hired_on      DATE,
    FOREIGN KEY (department_id) REFERENCES departments(id)
);

CREATE TABLE IF NOT EXISTS projects (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(150) NOT NULL,
    description TEXT,
    status      VARCHAR(30) NOT NULL DEFAULT 'active',
    budget      DECIMAL(15,2)
);

CREATE TABLE IF NOT EXISTS project_members (
    id         INT AUTO_INCREMENT PRIMARY KEY,
    project_id INT NOT NULL,
    employee_id INT NOT NULL,
    role       VARCHAR(60),
    FOREIGN KEY (project_id)  REFERENCES projects(id),
    FOREIGN KEY (employee_id) REFERENCES employees(id)
);

CREATE TABLE IF NOT EXISTS tasks (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    project_id  INT NOT NULL,
    assigned_to INT,
    title       VARCHAR(200) NOT NULL,
    status      VARCHAR(30) NOT NULL DEFAULT 'todo',
    due_date    DATE,
    FOREIGN KEY (project_id)  REFERENCES projects(id),
    FOREIGN KEY (assigned_to) REFERENCES employees(id)
);

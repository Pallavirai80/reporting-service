CREATE TABLE employees(
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    salary NUMERIC
);

INSERT INTO employees(name,salary)
VALUES
('John',50000),
('Alice',60000),
('Bob',70000);
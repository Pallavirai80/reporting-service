INSERT INTO report_templates (
    id,
    name,
    description,
    base_table,
    is_active
)
VALUES (
    '11111111-1111-1111-1111-111111111111',
    'Employee Report',
    'Employee Details',
    'employees',
    true
);

INSERT INTO report_columns (
    id,
    report_template_id,
    table_name,
    column_name,
    alias,
    display_order,
    is_visible
)
VALUES
(
'22222222-2222-2222-2222-222222222221',
'11111111-1111-1111-1111-111111111111',
'employees',
'id',
'employee_id',
1,
true
),
(
'22222222-2222-2222-2222-222222222222',
'11111111-1111-1111-1111-111111111111',
'employees',
'name',
'employee_name',
2,
true
),
(
'22222222-2222-2222-2222-222222222223',
'11111111-1111-1111-1111-111111111111',
'employees',
'salary',
'salary',
3,
true
);

INSERT INTO report_sorts(
id,
report_template_id,
column_name,
direction
)
VALUES(
'33333333-3333-3333-3333-333333333333',
'11111111-1111-1111-1111-111111111111',
'name',
'ASC'
);
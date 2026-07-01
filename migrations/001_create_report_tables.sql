CREATE TABLE report_templates (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    base_table VARCHAR(100) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE report_columns (
    id UUID PRIMARY KEY,
    report_template_id UUID REFERENCES report_templates(id) ON DELETE CASCADE,
    table_name VARCHAR(100) NOT NULL,
    column_name VARCHAR(100) NOT NULL,
    alias VARCHAR(100),
    display_order INT,
    is_visible BOOLEAN DEFAULT TRUE
);

CREATE TABLE report_joins (
    id UUID PRIMARY KEY,
    report_template_id UUID REFERENCES report_templates(id) ON DELETE CASCADE,
    join_type VARCHAR(20) NOT NULL,
    left_table VARCHAR(100) NOT NULL,
    left_column VARCHAR(100) NOT NULL,
    right_table VARCHAR(100) NOT NULL,
    right_column VARCHAR(100) NOT NULL
);

CREATE TABLE report_filters (
    id UUID PRIMARY KEY,
    report_template_id UUID REFERENCES report_templates(id) ON DELETE CASCADE,
    column_name VARCHAR(100) NOT NULL,
    operator VARCHAR(20) NOT NULL,
    data_type VARCHAR(20) NOT NULL
);

CREATE TABLE report_sorts (
    id UUID PRIMARY KEY,
    report_template_id UUID REFERENCES report_templates(id) ON DELETE CASCADE,
    column_name VARCHAR(100) NOT NULL,
    direction VARCHAR(4) DEFAULT 'ASC'
);
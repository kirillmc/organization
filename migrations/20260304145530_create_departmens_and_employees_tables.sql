-- +goose Up
-- +goose StatementBegin
create table if not exists departments
(
    id         serial primary key,
    name       varchar(200) not null,
    parent_id  integer references departments (id),
    created_at timestamp    not null default now()
);
-- TODO: name+parent_id - unique_idx (distinct)

create table if not exists employees
(
    id            serial primary key,
    department_id integer references departments (id),
    full_name_str varchar(200)         not null,
    position_str  varchar(200) not null,
    hired_at      date,
    created_at    timestamp    not null default now()
);
-- +goose StatementEnd

-- +goose Downn
-- +goose StatementBegin
drop table if exists employees;
drop table if exists departments;
-- +goose StatementEnd

-- +goose Up
alter table test_cases
    alter column expected_output type bytea[]
    using array[expected_output] || alternative_outputs;

alter table test_cases
    rename column expected_output to expected_outputs;

alter table test_cases
    drop column alternative_outputs,
    add constraint test_cases_expected_outputs_check check (
        case
            when array_ndims(expected_outputs) = 1 and array_lower(expected_outputs, 1) = 1
                then array_position(expected_outputs, null::bytea) is null
            else false
        end
    );

-- +goose Down
alter table test_cases
    add column alternative_outputs bytea[] not null default '{}';

update test_cases
set alternative_outputs = expected_outputs[2:];

alter table test_cases
    drop constraint test_cases_expected_outputs_check,
    alter column expected_outputs type bytea using expected_outputs[1],
    add constraint test_cases_alternative_outputs_check check (
        array_position(alternative_outputs, null::bytea) is null
    );

alter table test_cases
    rename column expected_outputs to expected_output;

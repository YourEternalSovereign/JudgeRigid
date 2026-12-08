-- +goose Up
alter table task_versions
    add column condition_image_src text,
    add column condition_image_alt text;

alter table test_cases
    drop constraint test_cases_comparison_kind_check,
    add constraint test_cases_comparison_kind_check check (
        comparison_kind in (
            'exact', 'text_equals_folded', 'text_contains_folded',
            'numeric_sequence', 'numeric_multiset', 'alic_nonconsecutive_digits',
            'alic_four_squares', 'alic_rotating_lattice'
        )
    );

-- +goose Down
alter table test_cases
    drop constraint test_cases_comparison_kind_check,
    add constraint test_cases_comparison_kind_check check (
        comparison_kind in (
            'exact', 'text_equals_folded', 'text_contains_folded',
            'numeric_sequence', 'numeric_multiset'
        )
    );

alter table task_versions
    drop column condition_image_src,
    drop column condition_image_alt;

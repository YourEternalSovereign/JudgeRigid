-- Alic catalog and tests, see Alic.LICENSE.
-- Sources in Alic: deploy/mysql/seed.sql, backend/tests/ci/topic1/test1_1.cpp through test1_5.cpp,
-- and backend/tests/ci/topic2/test2_1.cpp and backend/tests/ci/topic3/test3_1.cpp.
do $seed$
declare
    task_data jsonb;
    new_task_id bigint;
    new_version_id bigint;
begin
    for task_data in select value from jsonb_array_elements($catalog$
[
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-1",
    "title": "Старояпонский календарь",
    "statement": "В старояпонском календаре был принят 60-летний цикл, состоявший из пяти 12-летних подциклов. Подциклы обозначались названиями цвета: зеленый, красный, желтый, белый и черный. Внутри каждого подцикла годы носили названия животных: крысы, коровы, тигра, зайца, дракона, змеи, лошади, овцы, обезьяны, курицы, собаки и свиньи. 1984 год - год зеленой крысы - был началом очередного цикла.\n\nНаписать программу, которая вводит номер некоторого года нашей эры и печатает его название по старояпонскому календарю.\n\nПечатайте название в родительном падеже. Год 0 обрабатывайте по тому же циклу. При отрицательном годе напечатайте «Ошибка».",
    "cases": [
      {"position": 1, "input": "1984", "comparison_kind": "text_equals_folded", "expected_outputs": ["Год зеленой крысы", "Год зелёной крысы", "Год зеленого крысы", "Год зелёного крысы"]},
      {"position": 2, "input": "1785", "comparison_kind": "text_equals_folded", "expected_outputs": ["Год белой змеи", "Год белого змеи"]},
      {"position": 3, "input": "1996", "comparison_kind": "text_equals_folded", "expected_outputs": ["Год красной крысы", "Год красного крысы"]},
      {"position": 4, "input": "1995", "comparison_kind": "text_equals_folded", "expected_outputs": ["Год зеленой свиньи", "Год зелёной свиньи", "Год зеленого свиньи", "Год зелёного свиньи"]},
      {"position": 5, "input": "0", "comparison_kind": "text_equals_folded", "expected_outputs": ["Год черной обезьяны", "Год чёрной обезьяны", "Год черного обезьяны", "Год чёрного обезьяны"]},
      {"position": 6, "input": "2044", "comparison_kind": "text_equals_folded", "expected_outputs": ["Год зеленой крысы", "Год зелёной крысы", "Год зеленого крысы", "Год зелёного крысы"]},
      {"position": 7, "input": "-1", "comparison_kind": "text_contains_folded", "expected_outputs": ["Ошибка"]}
    ],
    "task_order": 1,
    "examples": [
      {"position": 1, "input": "1984", "expected_output": "Год зеленой крысы"}
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-2",
    "task_order": 2,
    "title": "Пересечение прямых",
    "statement": "Даны числа a₁, b₁, c₁, a₂, b₂, c₂. Напечатать координаты точки пересечения прямых, описываемых уравнениями\n\n\t\ta₁x + b₁y = c₁\n\t\ta₂x + b₂y = c₂\n\nлибо сообщить, что эти прямые совпадают, не пересекаются или вовсе не существуют.\n\nВведите шесть коэффициентов в порядке a₁ b₁ c₁ a₂ b₂ c₂. Если есть единственная точка пересечения, выведите x и y через пробел, округляя до шести значащих цифр. Для остальных случаев выведите «Прямые совпадают», «Прямые не пересекаются» или «Прямые не существуют». Уравнение 0 = c при c ≠ 0 означает, что решений нет. Если ровно одно уравнение является тождеством 0 = 0, выведите второе уравнение в виде ax + by = c.",
    "examples": [
      {"position": 1, "input": "1 0 2 0 1 4", "expected_output": "2 4"},
      {"position": 2, "input": "1 1 1 1 1 2", "expected_output": "Прямые не пересекаются"}
    ],
    "cases": [
      {"position": 1, "input": "1 0 5 0 1 3", "comparison_kind": "text_equals_folded", "expected_outputs": ["5 3"]},
      {"position": 2, "input": "1 2 3 1 0 0", "comparison_kind": "text_equals_folded", "expected_outputs": ["0 1.5"]},
      {"position": 3, "input": "2 -1 1 1 1 4", "comparison_kind": "text_equals_folded", "expected_outputs": ["1.66667 2.33333"]},
      {"position": 4, "input": "0 1 4 1 0 -2", "comparison_kind": "text_equals_folded", "expected_outputs": ["-2 4"]},
      {"position": 5, "input": "1 2 3 1 2 5", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые не пересекаются"]},
      {"position": 6, "input": "2 4 6 1 2 4", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые не пересекаются"]},
      {"position": 7, "input": "0 1 3 0 1 7", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые не пересекаются"]},
      {"position": 8, "input": "1 0 2 1 0 5", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые не пересекаются"]},
      {"position": 9, "input": "1 2 3 2 4 6", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые совпадают"]},
      {"position": 10, "input": "0 1 3 0 2 5", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые совпадают"]},
      {"position": 11, "input": "1 0 5 3 0 15", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые совпадают"]},
      {"position": 12, "input": "0 0 0 0 0 0", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые совпадают"]},
      {"position": 13, "input": "0 0 5 1 2 3", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые не существуют"]},
      {"position": 14, "input": "1 2 3 0 0 7", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые не существуют"]},
      {"position": 15, "input": "0 0 5 0 0 7", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые не существуют"]},
      {"position": 16, "input": "-1 2 -3 2 -4 6", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые совпадают"]},
      {"position": 17, "input": "0 2 4 0 -1 2", "comparison_kind": "text_equals_folded", "expected_outputs": ["Прямые совпадают"]},
      {"position": 18, "input": "0 0 0 1 2 3", "comparison_kind": "text_equals_folded", "expected_outputs": ["1x + 2y = 3"]}
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-3",
    "task_order": 3,
    "title": "Биквадратное уравнение",
    "statement": "Даны числа a, b и c (a≠0). Полностью исследовать биквадратное уравнение\n\n\t\tax⁴ + bx² + c = 0\n\nт.е. найти два или четыре вещественных корня, если корней нет, то сообщить об этом.\n\nВведите a b c через пробел. Выведите различные вещественные корни через пробел в любом порядке. Округляйте до шести значащих цифр. При отсутствии корней выведите «Корней нет». Если a = 0, выведите «Ошибка».",
    "examples": [
      {"position": 1, "input": "1 -13 36", "expected_output": "-3 -2 2 3"},
      {"position": 2, "input": "1 0 4", "expected_output": "Корней нет"}
    ],
    "cases": [
      {"position": 1, "input": "1 -5 4", "comparison_kind": "numeric_multiset", "expected_outputs": ["-2 -1 1 2"]},
      {"position": 2, "input": "1 0 1", "comparison_kind": "text_equals_folded", "expected_outputs": ["Корней нет"]},
      {"position": 3, "input": "1 0 0", "comparison_kind": "text_equals_folded", "expected_outputs": ["0"]},
      {"position": 4, "input": "1 -3 2", "comparison_kind": "numeric_multiset", "expected_outputs": ["-1.41421 -1 1 1.41421"]},
      {"position": 5, "input": "1 2 1", "comparison_kind": "text_equals_folded", "expected_outputs": ["Корней нет"]},
      {"position": 6, "input": "-1 5 -6", "comparison_kind": "numeric_multiset", "expected_outputs": ["-1.73205 -1.41421 1.41421 1.73205"]},
      {"position": 7, "input": "0 1 2", "comparison_kind": "text_contains_folded", "expected_outputs": ["Ошибка"]}
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-4",
    "task_order": 4,
    "title": "Вид треугольника",
    "statement": "Даны произвольные числа a, b, и c. Написать программу, которая проверяла бы, можно ли построить треугольник с такими длинами сторон, и если можно, то определить вид треугольника по соотношению сторон (равносторонний, равнобедренный, разносторонний) и по соотношению углов (остроугольный, прямоугольный, тупоугольный).\n\nПо результатам проверки вывести на экран соответствующее сообщение.\n\nВведите три длины через пробел. Если треугольник возможен, выведите его вид сначала по сторонам, затем по углам, разделив их запятой и пробелом. Иначе выведите «Нельзя построить».",
    "examples": [
      {"position": 1, "input": "2 3 4", "expected_output": "разносторонний, тупоугольный"},
      {"position": 2, "input": "2 2 4", "expected_output": "Нельзя построить"}
    ],
    "cases": [
      {"position": 1, "input": "5 5 7", "comparison_kind": "text_equals_folded", "expected_outputs": ["равнобедренный, остроугольный"]},
      {"position": 2, "input": "6 6 4", "comparison_kind": "text_equals_folded", "expected_outputs": ["равнобедренный, остроугольный"]},
      {"position": 3, "input": "1 1 1.41421", "comparison_kind": "text_equals_folded", "expected_outputs": ["равнобедренный, прямоугольный"]},
      {"position": 4, "input": "2 2 3", "comparison_kind": "text_equals_folded", "expected_outputs": ["равнобедренный, тупоугольный"]},
      {"position": 5, "input": "5 5 5", "comparison_kind": "text_equals_folded", "expected_outputs": ["равносторонний, остроугольный"]},
      {"position": 6, "input": "0.7 0.7 0.7", "comparison_kind": "text_equals_folded", "expected_outputs": ["равносторонний, остроугольный"]},
      {"position": 7, "input": "3 4 6", "comparison_kind": "text_equals_folded", "expected_outputs": ["разносторонний, тупоугольный"]},
      {"position": 8, "input": "4 5 6", "comparison_kind": "text_equals_folded", "expected_outputs": ["разносторонний, остроугольный"]},
      {"position": 9, "input": "2.5 3.1 3.7", "comparison_kind": "text_equals_folded", "expected_outputs": ["разносторонний, остроугольный"]},
      {"position": 10, "input": "3 4 5", "comparison_kind": "text_equals_folded", "expected_outputs": ["разносторонний, прямоугольный"]},
      {"position": 11, "input": "0 0 0", "comparison_kind": "text_equals_folded", "expected_outputs": ["Нельзя построить"]},
      {"position": 12, "input": "0 4 5", "comparison_kind": "text_equals_folded", "expected_outputs": ["Нельзя построить"]},
      {"position": 13, "input": "1 2 3", "comparison_kind": "text_equals_folded", "expected_outputs": ["Нельзя построить"]},
      {"position": 14, "input": "5 1 2", "comparison_kind": "text_equals_folded", "expected_outputs": ["Нельзя построить"]},
      {"position": 15, "input": "1 2 4", "comparison_kind": "text_equals_folded", "expected_outputs": ["Нельзя построить"]},
      {"position": 16, "input": "-3 -4 -5", "comparison_kind": "text_equals_folded", "expected_outputs": ["Нельзя построить"]},
      {"position": 17, "input": "-1 2 3", "comparison_kind": "text_equals_folded", "expected_outputs": ["Нельзя построить"]}
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-5",
    "task_order": 5,
    "title": "Юлианский календарь",
    "statement": "Даны натуральные числа d, m, y обозначающие дату (число, месяц, год) по юлианскому календарю (\"старый стиль\"). Получить эту дату по современному григорианскому календарю. Расхождение между датами определяется тем, что в юлианском календаре каждый год, номер которого делится на 4, является високосным, и из этого правила нет никаких исключений, а в григорианском календаре из числа високосных исключаются те годы, номера которых делятся на 100 и не делятся на 400.\n\nВведите день, месяц и год через пробел. Выведите преобразованную дату в том же порядке. Для некорректной входной даты выведите сообщение со словом «Ошибка».",
    "examples": [
      {"position": 1, "input": "1 4 2024", "expected_output": "14 4 2024"},
      {"position": 2, "input": "20 12 2024", "expected_output": "2 1 2025"}
    ],
    "cases": [
      {"position": 1, "input": "5 10 1582", "comparison_kind": "text_equals_folded", "expected_outputs": ["15 10 1582"]},
      {"position": 2, "input": "1 3 1900", "comparison_kind": "text_equals_folded", "expected_outputs": ["14 3 1900"]},
      {"position": 3, "input": "29 2 2000", "comparison_kind": "text_equals_folded", "expected_outputs": ["13 3 2000"]},
      {"position": 4, "input": "1 1 2024", "comparison_kind": "text_equals_folded", "expected_outputs": ["14 1 2024"]},
      {"position": 5, "input": "30 12 2023", "comparison_kind": "text_equals_folded", "expected_outputs": ["12 1 2024"]},
      {"position": 6, "input": "1 3 2100", "comparison_kind": "text_equals_folded", "expected_outputs": ["15 3 2100"]},
      {"position": 7, "input": "1 3 100", "comparison_kind": "text_equals_folded", "expected_outputs": ["28 2 100"]},
      {"position": 8, "input": "1 1 1", "comparison_kind": "text_equals_folded", "expected_outputs": ["-1 1 1"]},
      {"position": 9, "input": "1 13 1600", "comparison_kind": "text_contains_folded", "expected_outputs": ["Ошибка"]},
      {"position": 10, "input": "40 2 1500", "comparison_kind": "text_contains_folded", "expected_outputs": ["Ошибка"]}
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-1",
    "title": "Автоморфные числа",
    "statement": "Автоморфными называются числа, которые содержатся в последних разрядах их квадрата, например\n\n\t\t5 = 25\n\t\t25 = 625\n\nНапишите программу для нахождения заданного количества автоморфных чисел.\n\nНачните с наименьших неотрицательных автоморфных чисел, включая 0 и 1. Для каждого напечатайте само число и его квадрат. При отрицательном количестве напечатайте «Ошибка».",
    "cases": [
      {"position": 1, "input": "3", "comparison_kind": "numeric_multiset", "expected_outputs": ["0 0 1 1 5 25"]},
      {"position": 2, "input": "5", "comparison_kind": "numeric_multiset", "expected_outputs": ["0 0 1 1 5 25 6 36 25 625"]},
      {"position": 3, "input": "10", "comparison_kind": "numeric_multiset", "expected_outputs": ["0 0 1 1 5 25 6 36 25 625 76 5776 376 141376 625 390625 9376 87909376 90625 8212890625"]},
      {"position": 4, "input": "-1", "comparison_kind": "text_contains_folded", "expected_outputs": ["Ошибка"]}
    ],
    "task_order": 1,
    "examples": [
      {"position": 1, "input": "2", "expected_output": "0 0\n1 1"}
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-1",
    "title": "Улитка",
    "statement": "Ввести число n и заполнить двумерный массив размера n×n числами 1, 2, 3, ... по спирали.\n\nНачните с левой верхней клетки, двигайтесь вправо и далее по часовой стрелке к центру. Выведите матрицу построчно. При отрицательном размере напечатайте «Ошибка».",
    "cases": [
      {"position": 1, "input": "3", "comparison_kind": "numeric_sequence", "expected_outputs": ["1 2 3 8 9 4 7 6 5"]},
      {"position": 2, "input": "4", "comparison_kind": "numeric_sequence", "expected_outputs": ["1 2 3 4 12 13 14 5 11 16 15 6 10 9 8 7"]},
      {"position": 3, "input": "5", "comparison_kind": "numeric_sequence", "expected_outputs": ["1 2 3 4 5 16 17 18 19 6 15 24 25 20 7 14 23 22 21 8 13 12 11 10 9"]},
      {"position": 4, "input": "6", "comparison_kind": "numeric_sequence", "expected_outputs": ["1 2 3 4 5 6 20 21 22 23 24 7 19 32 33 34 25 8 18 31 36 35 26 9 17 30 29 28 27 10 16 15 14 13 12 11"]},
      {"position": 5, "input": "1", "comparison_kind": "numeric_sequence", "expected_outputs": ["1"]},
      {"position": 6, "input": "2", "comparison_kind": "numeric_sequence", "expected_outputs": ["1 2 4 3"]},
      {"position": 7, "input": "-1", "comparison_kind": "text_contains_folded", "expected_outputs": ["Ошибка"]}
    ],
    "task_order": 1,
    "examples": [
      {"position": 1, "input": "3", "expected_output": "1 2 3\n8 9 4\n7 6 5"}
    ]
  }
]
$catalog$::jsonb)
    loop
        insert into topics (slug, title, sort_order)
        values (
            task_data->>'topic_slug', task_data->>'topic_title',
            (task_data->>'topic_order')::integer
        )
        on conflict (slug) do nothing;

        insert into tasks (topic_id, slug, sort_order)
        select id, task_data->>'slug', (task_data->>'task_order')::integer
        from topics
        where slug = task_data->>'topic_slug'
        on conflict (slug) do nothing
        returning id into new_task_id;

        if new_task_id is null then
            continue;
        end if;

        insert into task_versions (
            task_id, version, title, statement, submission_kind,
            checker_kind, time_limit_ms, memory_limit_bytes, output_limit_bytes, published_at
        )
        values (
            new_task_id, 1, task_data->>'title', task_data->>'statement', 'program',
            'alic_iotest_v1', 1000, 64 * 1024 * 1024, 16 * 1024, now()
        )
        returning id into new_version_id;

        insert into task_examples (task_version_id, position, input, expected_output)
        select new_version_id, example.position, example.input, example.expected_output
        from jsonb_to_recordset(task_data->'examples')
            as example(position integer, input text, expected_output text);

        insert into test_cases (
            task_version_id, position, input, expected_outputs, comparison_kind
        )
        select new_version_id, c.position, convert_to(c.input, 'UTF8'),
               array(
                   select convert_to(output, 'UTF8')
                   from unnest(c.expected_outputs) with ordinality as variants(output, position)
                   order by position
               ), c.comparison_kind
        from jsonb_to_recordset(task_data->'cases')
             as c(position integer, input text, comparison_kind text, expected_outputs text[]);

        update tasks
        set published_version_id = new_version_id
        where id = new_task_id;
    end loop;
end;
$seed$;

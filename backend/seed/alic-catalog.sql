-- Alic catalog and official test cases. See Alic.LICENSE.
-- Source: Alic revision 54ca5df, deploy/mysql/seed.sql and backend/tests/ci/topic{1,2,3}.
-- JudgeRigid adds a fifth automorphic-numbers case.
-- Catalog-only tasks stay visible and accept submissions after tests are added.
do $import$
declare
    entry jsonb;
    imported_task_id bigint;
    current_version_id bigint;
    imported_version_id bigint;
    next_version integer;
begin
    perform pg_advisory_xact_lock(hashtext('judgerigid:alic-catalog')::bigint);
    for entry in select value from jsonb_array_elements($catalog$
[
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-1",
    "task_order": 1,
    "title": "Старояпонский календарь",
    "statement": "\tВ старояпонском календаре был принят 60-летний цикл, состоявший из пяти 12-летних подциклов. Подциклы обозначались названиями цвета: зеленый, красный, желтый, белый и черный. Внутри каждого подцикла годы носили названия животных: крысы, коровы, тигра, зайца, дракона, змеи, лошади, овцы, обезьяны, курицы, собаки и свиньи. 1984 год - год зеленой крысы - был началом очередного цикла.\n\nНаписать программу, которая вводит номер некоторого года нашей эры и печатает его название по старояпонскому календарю.\n\nВывод названий должен быть в родительном падеже.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [
      {
        "position": 1,
        "input": "1984",
        "expected_output": "Год зеленой крысы"
      }
    ],
    "cases": [
      {
        "position": 1,
        "input": "1984",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Год зеленой крысы",
          "Год зелёной крысы",
          "Год зеленого крысы",
          "Год зелёного крысы"
        ]
      },
      {
        "position": 2,
        "input": "1785",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Год белой змеи",
          "Год белого змеи"
        ]
      },
      {
        "position": 3,
        "input": "1996",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Год красной крысы",
          "Год красного крысы"
        ]
      },
      {
        "position": 4,
        "input": "1995",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Год зеленой свиньи",
          "Год зелёной свиньи",
          "Год зеленого свиньи",
          "Год зелёного свиньи"
        ]
      },
      {
        "position": 5,
        "input": "0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Год черной обезьяны",
          "Год чёрной обезьяны",
          "Год черного обезьяны",
          "Год чёрного обезьяны"
        ]
      },
      {
        "position": 6,
        "input": "2044",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Год зеленой крысы",
          "Год зелёной крысы",
          "Год зеленого крысы",
          "Год зелёного крысы"
        ]
      },
      {
        "position": 7,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-2",
    "task_order": 2,
    "title": "Пересечение прямых",
    "statement": "\tДаны числа a₁, b₁, c₁, a₂, b₂, c₂. Напечатать координаты точки пересечения прямых, описываемых уравнениями\n\n\t\ta₁x + b₁y = c₁\n\t\ta₂x + b₂y = c₂\n\nлибо сообщить, что эти прямые совпадают, не пересекаются или вовсе не существуют.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1 0 5 0 1 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "5 3"
        ]
      },
      {
        "position": 2,
        "input": "1 2 3 1 0 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "0 1.5"
        ]
      },
      {
        "position": 3,
        "input": "2 -1 1 1 1 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1.66667 2.33333"
        ]
      },
      {
        "position": 4,
        "input": "0 1 4 1 0 -2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "-2 4"
        ]
      },
      {
        "position": 5,
        "input": "1 2 3 1 2 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые не пересекаются"
        ]
      },
      {
        "position": 6,
        "input": "2 4 6 1 2 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые не пересекаются"
        ]
      },
      {
        "position": 7,
        "input": "0 1 3 0 1 7",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые не пересекаются"
        ]
      },
      {
        "position": 8,
        "input": "1 0 2 1 0 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые не пересекаются"
        ]
      },
      {
        "position": 9,
        "input": "1 2 3 2 4 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые совпадают"
        ]
      },
      {
        "position": 10,
        "input": "0 1 3 0 2 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые совпадают"
        ]
      },
      {
        "position": 11,
        "input": "1 0 5 3 0 15",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые совпадают"
        ]
      },
      {
        "position": 12,
        "input": "0 0 0 0 0 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые совпадают"
        ]
      },
      {
        "position": 13,
        "input": "0 0 5 1 2 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые не существуют"
        ]
      },
      {
        "position": 14,
        "input": "1 2 3 0 0 7",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые не существуют"
        ]
      },
      {
        "position": 15,
        "input": "0 0 5 0 0 7",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые не существуют"
        ]
      },
      {
        "position": 16,
        "input": "-1 2 -3 2 -4 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые совпадают"
        ]
      },
      {
        "position": 17,
        "input": "0 2 4 0 -1 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые совпадают"
        ]
      },
      {
        "position": 18,
        "input": "0 0 0 1 2 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1x + 2y = 3"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-3",
    "task_order": 3,
    "title": "Биквадратное уравнение",
    "statement": "\tДаны числа a, b и c (a≠0). Полностью исследовать биквадратное уравнение\n\n\t\tax⁴ + bx² + c = 0\n\nт.е. найти два или четыре вещественных корня, если корней нет, то сообщить об этом.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1 -5 4",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "-2 -1 1 2"
        ]
      },
      {
        "position": 2,
        "input": "1 0 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Корней нет"
        ]
      },
      {
        "position": 3,
        "input": "1 0 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "0"
        ]
      },
      {
        "position": 4,
        "input": "1 -3 2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "-1.41421 -1 1 1.41421"
        ]
      },
      {
        "position": 5,
        "input": "1 2 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Корней нет"
        ]
      },
      {
        "position": 6,
        "input": "-1 5 -6",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "-1.73205 -1.41421 1.41421 1.73205"
        ]
      },
      {
        "position": 7,
        "input": "0 1 2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-4",
    "task_order": 4,
    "title": "Вид треугольника",
    "statement": "\tДаны произвольные числа a, b, и c. Написать программу, которая проверяла бы, можно ли построить треугольник с такими длинами сторон, и если можно, то определить вид треугольника по соотношению сторон (равносторонний, равнобедренный, разносторонний) и по соотношению углов (остроугольный, прямоугольный, тупоугольный).\n\nПо результатам проверки вывести на экран соответствующее сообщение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "5 5 7",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "равнобедренный, остроугольный"
        ]
      },
      {
        "position": 2,
        "input": "6 6 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "равнобедренный, остроугольный"
        ]
      },
      {
        "position": 3,
        "input": "1 1 1.41421",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "равнобедренный, прямоугольный"
        ]
      },
      {
        "position": 4,
        "input": "2 2 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "равнобедренный, тупоугольный"
        ]
      },
      {
        "position": 5,
        "input": "5 5 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "равносторонний, остроугольный"
        ]
      },
      {
        "position": 6,
        "input": "0.7 0.7 0.7",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "равносторонний, остроугольный"
        ]
      },
      {
        "position": 7,
        "input": "3 4 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "разносторонний, тупоугольный"
        ]
      },
      {
        "position": 8,
        "input": "4 5 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "разносторонний, остроугольный"
        ]
      },
      {
        "position": 9,
        "input": "2.5 3.1 3.7",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "разносторонний, остроугольный"
        ]
      },
      {
        "position": 10,
        "input": "3 4 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "разносторонний, прямоугольный"
        ]
      },
      {
        "position": 11,
        "input": "0 0 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить"
        ]
      },
      {
        "position": 12,
        "input": "0 4 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить"
        ]
      },
      {
        "position": 13,
        "input": "1 2 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить"
        ]
      },
      {
        "position": 14,
        "input": "5 1 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить"
        ]
      },
      {
        "position": 15,
        "input": "1 2 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить"
        ]
      },
      {
        "position": 16,
        "input": "-3 -4 -5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить"
        ]
      },
      {
        "position": 17,
        "input": "-1 2 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-5",
    "task_order": 5,
    "title": "Юлианский календарь",
    "statement": "\tДаны натуральные числа d, m, y обозначающие дату (число, месяц, год) по юлианскому календарю (\"старый стиль\"). Получить эту дату по современному григорианскому календарю. Расхождение между датами определяется тем, что в юлианском календаре каждый год, номер которого делится на 4, является високосным, и из этого правила нет никаких исключений, а в григорианском календаре из числа високосных исключаются те годы, номера которых делятся на 100 и не делятся на 400.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "5 10 1582",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "15 10 1582"
        ]
      },
      {
        "position": 2,
        "input": "1 3 1900",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "14 3 1900"
        ]
      },
      {
        "position": 3,
        "input": "29 2 2000",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "13 3 2000"
        ]
      },
      {
        "position": 4,
        "input": "1 1 2024",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "14 1 2024"
        ]
      },
      {
        "position": 5,
        "input": "30 12 2023",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "12 1 2024"
        ]
      },
      {
        "position": 6,
        "input": "1 3 2100",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "15 3 2100"
        ]
      },
      {
        "position": 7,
        "input": "1 3 100",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "28 2 100"
        ]
      },
      {
        "position": 8,
        "input": "1 1 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "-1 1 1"
        ]
      },
      {
        "position": 9,
        "input": "1 13 1600",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 10,
        "input": "40 2 1500",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-6",
    "task_order": 6,
    "title": "Треугольник - из отрезков",
    "statement": "\tДаны числа l₁, a₁, l₂, a₂, l₃, a₃, определяющие соответственно длины трех отрезков прямых и углы их наклона к оси абсцисс Ox. Выяснить, можно ли из этих отрезков построить треугольник путем их параллельного перемещения по координатной плоскости.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 0 4 90 5 180",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить треугольник"
        ]
      },
      {
        "position": 2,
        "input": "5 0 5 120 5 240",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Можно построить треугольник"
        ]
      },
      {
        "position": 3,
        "input": "1 0 2 90 10 180",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить треугольник"
        ]
      },
      {
        "position": 4,
        "input": "3 30 4 30 5 30",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя построить треугольник"
        ]
      },
      {
        "position": 5,
        "input": "-5 0 5 120 5 240",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-7",
    "task_order": 7,
    "title": "Оптовые закупки",
    "statement": "\tОдна тетрадь стоит 20 центов. Тетради упакованы в пачки по 20 штук. Если покупать пачку тетрадей, то ее стоимость составит 3.7$. Пачки уложены в коробки по 20 пачек. При покупке 1 коробки взимается плата 70$. Составьте программу, определяющую по количеству тетрадей, которые хочет приобрести покупатель, число коробок, пачек и отдельных тетрадей, которые ему следует купить из условия максимальной выгоды (возможно, предлагающую приобрести большее количество тетрадей за те же или меньшие деньги с учетом оптовых цен), и подсчитывающую общую стоимость покупки.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "5 5 0 0 1.00"
        ]
      },
      {
        "position": 2,
        "input": "19",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "20 0 1 0 3.70"
        ]
      },
      {
        "position": 3,
        "input": "39",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "40 0 2 0 7.40"
        ]
      },
      {
        "position": 4,
        "input": "300",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "300 0 15 0 55.50"
        ]
      },
      {
        "position": 5,
        "input": "419",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "420 0 1 1 73.70"
        ]
      },
      {
        "position": 6,
        "input": "435",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "435 15 1 1 76.70"
        ]
      },
      {
        "position": 7,
        "input": "0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "0 0 0 0 0.00"
        ]
      },
      {
        "position": 8,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-8",
    "task_order": 8,
    "title": "Заполнить фигуру",
    "statement": "\tДля фигуры рис.11 напишите программу, которая распечатывает какую-либо комбинацию заполнения ее клеток цифрами от 1 до 8 (пять различных цифр одновременно) при соблюдении условия, что в смежных клетках не находятся последовательные цифры (смежные клетки имеют общую сторону), а цифра в верхней клетке задается пользователем.",
    "condition_image_src": "/images/1_8.png",
    "condition_image_alt": "Рисунок 11",
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 2,
        "input": "2",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 3,
        "input": "3",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 4,
        "input": "4",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 5,
        "input": "5",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 6,
        "input": "6",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 7,
        "input": "7",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 8,
        "input": "8",
        "comparison_kind": "alic_nonconsecutive_digits",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 9,
        "input": "9",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 10,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-9",
    "task_order": 9,
    "title": "Точки в разных полуплоскостях",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂, a, b, c ('a' и 'b' одновременно не равны нулю). Известно, что точки (x₁,y₁) и (x₂,y₂) не лежат на прямой l, заданной уравнением ax + by + c = 0. Прямая l разбивает координатную плоскость на две полуплоскости.\nВыяснить, верно ли, что точки (x₁,y₁) и (x₂,y₂) принадлежат разным полуплоскостям.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "0 0 2 0 1 0 -1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Верно"
        ]
      },
      {
        "position": 2,
        "input": "0 0 0 2 0 1 -3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не верно"
        ]
      },
      {
        "position": 3,
        "input": "0 1 1 0 1 -1 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Верно"
        ]
      },
      {
        "position": 4,
        "input": "-5 10 3 7 2 0 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Верно"
        ]
      },
      {
        "position": 5,
        "input": "-1 8 2 10 0 1 -5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не верно"
        ]
      },
      {
        "position": 6,
        "input": "-2 -1 4 3 0 3 -6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Верно"
        ]
      },
      {
        "position": 7,
        "input": "1.5 2.3 -0.7 1.8 0.5 -1.2 2.7",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не верно"
        ]
      },
      {
        "position": 8,
        "input": "0 3 2 4 1 0 -2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 9,
        "input": "0 0 1 1 0 0 5",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-10",
    "task_order": 10,
    "title": "Задача о двух прямых",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂, x₃, y₃, x₄, y₄; (x₁,y₁) и (x₂,y₂) определяет координаты двух точек, расположенных на первой прямой, а (x₃,y₃) и (x₄,y₄) - соответственно координаты двух точек, расположенных на второй прямой.\nОпределить взаимное расположение прямых (перпендикулярны,параллельны,пересекаются под некоторым углом).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "0 0 1 1 0 1 1 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые перпендикулярны"
        ]
      },
      {
        "position": 2,
        "input": "0 0 2 1 1 1 3 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые параллельны"
        ]
      },
      {
        "position": 3,
        "input": "1 2 4 2 2 1 2 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые перпендикулярны"
        ]
      },
      {
        "position": 4,
        "input": "2 0 2 5 -1 1 -1 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые параллельны"
        ]
      },
      {
        "position": 5,
        "input": "0 0 2 2 1 1 3 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые параллельны"
        ]
      },
      {
        "position": 6,
        "input": "1 1 2 2 1 2 2 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые перпендикулярны"
        ]
      },
      {
        "position": 7,
        "input": "1.5 2.3 3.7 4.1 -0.5 1.2 2.3 3.8",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямые пересекаются под некоторым углом"
        ]
      },
      {
        "position": 8,
        "input": "1 1 1 1 0 0 2 2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-11",
    "task_order": 11,
    "title": "Четвертая вершина",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂, x₃, y₃. Известно, что точки с координатами (x₁,y₁), (x₂,y₂), (x₃,y₃) являются вершинами прямоугольника.\nОпределить координаты четвертой вершины прямоугольника.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "0 0 4 0 0 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "4 3"
        ]
      },
      {
        "position": 2,
        "input": "2 3 7 3 2 8",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "7 8"
        ]
      },
      {
        "position": 3,
        "input": "0 0 0 5 5 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "5 5"
        ]
      },
      {
        "position": 4,
        "input": "-2 -2 -2 3 4 -2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "4 3"
        ]
      },
      {
        "position": 5,
        "input": "1.5 2.5 1.5 5.5 4.5 2.5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "4.5 5.5"
        ]
      },
      {
        "position": 6,
        "input": "0 0 1 1 2 2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-12",
    "task_order": 12,
    "title": "Прямоугольники",
    "statement": "\tДаны положительные действительные числа a, b, c, d.\nВыяснить, можно ли один из прямоугольников целиком поместить внутри другого прямоугольника. Числа 'a', 'b' определяют стороны первого прямоугольника, а 'c' и 'd' - стороны второго прямоугольника.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 4 5 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1 помещается в 2"
        ]
      },
      {
        "position": 2,
        "input": "5 6 3 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "2 помещается в 1"
        ]
      },
      {
        "position": 3,
        "input": "0.5 0.6 0.6 0.5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1 помещается в 2"
        ]
      },
      {
        "position": 4,
        "input": "4 3 2.71 3.14",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "2 помещается в 1"
        ]
      },
      {
        "position": 5,
        "input": "7 4 8 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Прямоугольники нельзя поместить друг в друга"
        ]
      },
      {
        "position": 6,
        "input": "-3 4 5 6",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 7,
        "input": "3 0 5 6",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-13",
    "task_order": 13,
    "title": "Выпуклый четырехугольник",
    "statement": "\tЧетырехугольник задан координатами вершин (x₁,y₁), (x₂,y₂), (x₃,y₃), (x₄,y₄) при их последовательном обходе. Определить, является ли четырехугольник выпуклым.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "0 0 2 0 2 2 0 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Выпуклый"
        ]
      },
      {
        "position": 2,
        "input": "0 0 3 0 1 2 3 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Невыпуклый"
        ]
      },
      {
        "position": 3,
        "input": "0 0 3.5 0.2 3.3 3.3 0.1 3.1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Выпуклый"
        ]
      },
      {
        "position": 4,
        "input": "0 0 4 0 1 1 0 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Невыпуклый"
        ]
      },
      {
        "position": 5,
        "input": "0 0 1 0 2 0 1 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Выпуклый"
        ]
      },
      {
        "position": 6,
        "input": "0 0 2 1 1 0 2 -1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Невыпуклый"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-14",
    "task_order": 14,
    "title": "Ход конем",
    "statement": "\tПоле шахматной доски определяется парой натуральных чисел: первое число - номер вертикали, второе - номер горизонтали (вертикали нумеруются слева направо, горизонтали - снизу вверх). Шахматная доска имеет размер 8x8. Даны натуральные числа i, j, k, l. Определить, можно ли с поля (i, j) одним ходом коня попасть на поле (k, l). Если нет, то выяснить, можно ли это сделать за два хода, если можно, то указать поле, на которое приводит первый ход (конь ходит буквой \"Г\").",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "4 4 6 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Один ход"
        ]
      },
      {
        "position": 2,
        "input": "4 4 5 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "6 3",
          "3 6"
        ]
      },
      {
        "position": 3,
        "input": "1 1 1 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя попасть"
        ]
      },
      {
        "position": 4,
        "input": "1 1 2 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Один ход"
        ]
      },
      {
        "position": 5,
        "input": "5 3 2 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "3 4",
          "4 5"
        ]
      },
      {
        "position": 6,
        "input": "1 9 2 4",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-15",
    "task_order": 15,
    "title": "Цифровая последовательность",
    "statement": "\tДано целое число k, 1 ≤ k ≤ 180. Определите, какая цифра находится в k-й позиции цифровой последовательности, образованной поразрядной записью всех чисел от 10 до 99: 101112131415 ... 9899.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1"
        ]
      },
      {
        "position": 2,
        "input": "180",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "9"
        ]
      },
      {
        "position": 3,
        "input": "18",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "8"
        ]
      },
      {
        "position": 4,
        "input": "114",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "6"
        ]
      },
      {
        "position": 5,
        "input": "176",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "7"
        ]
      },
      {
        "position": 6,
        "input": "0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-16",
    "task_order": 16,
    "title": "Пересечение отрезков",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂, x₃, y₃, x₄, y₄. Известно, что точки (x₁,y₁) и (x₂,y₂) различны и определяют концы первого отрезка прямой на плоскости, точки (x₃,y₃) и (x₄,y₄) также различны и определяют концы второго отрезка.\nВыяснить, пересекаются ли эти отрезки.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "0 0 2 2 0 2 2 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Пересекаются"
        ]
      },
      {
        "position": 2,
        "input": "0 0 1 1 2 2 3 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не пересекаются"
        ]
      },
      {
        "position": 3,
        "input": "0.0 0.0 1.5 0.0 1.5 0.0 2.5 1.2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Пересекаются"
        ]
      },
      {
        "position": 4,
        "input": "0 0 1 0 2 0 3 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не пересекаются"
        ]
      },
      {
        "position": 5,
        "input": "0.25 0.75 2.25 1.75 0.75 1.25 2.75 0.25",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Пересекаются"
        ]
      },
      {
        "position": 6,
        "input": "0 0 0 0 1 1 2 2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-17",
    "task_order": 17,
    "title": "Исследование системы уравнений",
    "statement": "\tИзвестно, что система двух алгебраических уравнений с двумя неизвестными\n\n\ta₁₁x₁ + a₁₂x₂ = b₁\n\ta₂₁x₁ + a₂₂x₂ = b₂\n\nимеет:\n\t1) единственное решение, если коэффициенты уравнений непропорциональны;\n\t2) бесконечное множество решений, если пропорциональны коэффициенты и свободные члены;\n\t3) не имеет решений, если коэффициенты пропорциональны, а свободные члены - нет.\n\tНапишите программу исследования системы алгебраических уравнений второго порядка.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "2 3 8 4 1 6",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 2"
        ]
      },
      {
        "position": 2,
        "input": "2 4 6 1 2 3",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Бесконечно много решений"
        ]
      },
      {
        "position": 3,
        "input": "2 4 6 1 2 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нет решений"
        ]
      },
      {
        "position": 4,
        "input": "5 -3 7 -2 4 2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2.42857 1.71429"
        ]
      },
      {
        "position": 5,
        "input": "0 0 0 0 0 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Бесконечно много решений"
        ]
      },
      {
        "position": 6,
        "input": "0 1 2 0 2 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нет решений"
        ]
      },
      {
        "position": 7,
        "input": "0.5 0.25 2.0 0.75 0.5 3.5",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 4"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-18",
    "task_order": 18,
    "title": "Преобразовать дату",
    "statement": "\tДаны целые числа day, month, year. Проверьте возможность существования этой даты и в случае положительного результата выведите её в следующем формате: число в цифровом представлении, символьное название месяца, год также в виде числа.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "8 9 2006",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "8 сентября 2006"
        ]
      },
      {
        "position": 2,
        "input": "32 19 1984",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не существует"
        ]
      },
      {
        "position": 3,
        "input": "29 2 2008",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "29 февраля 2008"
        ]
      },
      {
        "position": 4,
        "input": "31 4 2026",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не существует"
        ]
      },
      {
        "position": 5,
        "input": "31 8 2024",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "31 августа 2024"
        ]
      },
      {
        "position": 6,
        "input": "-1 7 890654",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не существует"
        ]
      },
      {
        "position": 7,
        "input": "15 11 6875875",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "15 ноября 6875875"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-19",
    "task_order": 19,
    "title": "Круг и квадрат",
    "statement": "\tДаны два вещественных числа: площадь круга Sₖₚ и площадь квадрата Sₖᵦ. Определить, поместится ли круг в квадрате или квадрат в круге.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "12 16",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Круг помещается в квадрате"
        ]
      },
      {
        "position": 2,
        "input": "25 12",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Квадрат помещается в круге"
        ]
      },
      {
        "position": 3,
        "input": "5 5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Обе фигуры могут поместиться друг в друге"
        ]
      },
      {
        "position": 4,
        "input": "3 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Фигуры не могут поместиться друг в друге"
        ]
      },
      {
        "position": 5,
        "input": "25 20.25",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Фигуры не могут поместиться друг в друге"
        ]
      },
      {
        "position": 6,
        "input": "0.01 0.03",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Круг помещается в квадрате"
        ]
      },
      {
        "position": 7,
        "input": "-1 2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-20",
    "task_order": 20,
    "title": "Переполнение разрядной сетки",
    "statement": "\tДаны целые числа A и B. Определить, возникнет ли переполнение разрядной сетки (выход за допустимый диапазон), если числа A и B сложить.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "10 20",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Переполнения не будет"
        ]
      },
      {
        "position": 2,
        "input": "2147483647 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Переполнение!"
        ]
      },
      {
        "position": 3,
        "input": "2147483647 -5",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Переполнения не будет"
        ]
      },
      {
        "position": 4,
        "input": "-2147483648 -1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Переполнение!"
        ]
      },
      {
        "position": 5,
        "input": "-2147483648 10",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Переполнения не будет"
        ]
      },
      {
        "position": 6,
        "input": "200000000 2000000000",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Переполнение!"
        ]
      },
      {
        "position": 7,
        "input": "-200000000 -2000000000",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Переполнение!"
        ]
      }
    ]
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-21",
    "task_order": 21,
    "title": "Центр квадрата",
    "statement": "\tКвадрат задан координатами своих вершин (x₁,y₁), (x₂,y₂), (x₃,y₃), (x₄,y₄). Определить, в какой четверти координатной плоскости находится центр квадрата.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-22",
    "task_order": 22,
    "title": "Меткий стрелок",
    "statement": "\tТраектория снаряда, вылетающего из орудия под углом α с начальной скоростью V₀, описывается уравнениями:\n\n\tx = V₀cos(αt)\n\ty = V₀sin(αt) - gt²/2\n\nгде 't' - время полета, 'g' - ускорение свободного падения.\nОпределить поразит ли снаряд цель размером 'P', расположенную в плоскости ствола орудия на расстояния 'R' и высоте 'H' (см. рис.12).",
    "condition_image_src": "/images/1_22.png",
    "condition_image_alt": "Рисунок 12",
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-23",
    "task_order": 23,
    "title": "Количество дней",
    "statement": "\tДаны натуральные числа day₁, month₁, year₁ и day₂, month₂, year₂, которые указывают две даты (число, месяц и год). Вычислить количество дней, прошедших между этими двумя датами.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-24",
    "task_order": 24,
    "title": "Четырехугольник",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂, x₃, y₃, x₄, y₄, которые определяют координаты вершин выпуклого четырехугольника при их последовательном обходе (x₁,y₁), (x₂,y₂), (x₃,y₃), (x₄,y₄). Определить вид четырехугольника.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-25",
    "task_order": 25,
    "title": "Корни квадратного уравнения",
    "statement": "\tНапиши программу нахождения корней квадратного уравнения\n\n\tax² + bx + c = 0\n\nКорни определяйте по формуле\n\n\t\t−b ± √(b² − 4ac)\n\tx = ────────────────\n\t\t\t   2a\n\nПроверьте правильность путем подстановки найденных корней в исходное уравнение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-26",
    "task_order": 26,
    "title": "Клетки шахматного поля",
    "statement": "\tПоле шахматной доски определяется парой натуральных чисел, каждое из которых не превосходит восьми: первое число - номер вертикали, второе - номер горизонтали (вертикали нумеруются слева направо, горизонтали - снизу вверх). Даны натуральные числа p, q, r, s. Определить, являются ли поля (p,q) и (r,s) полями одного цвета.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-27",
    "task_order": 27,
    "title": "Точка в кольце",
    "statement": "\tВводятся координаты некоторой точки. Определить, принадлежит ли точка кольцу, образованному двумя концентрическими окружностями радиусов R₁ и R₂ с центром в точке (x₀,y₀).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-28",
    "task_order": 28,
    "title": "Прямоугольники",
    "statement": "\tДаны действительные положительные числа a, b, c, d. Выяснить, можно ли прямоугольник со сторонами a, b поместить внутри прямоугольника со сторонами c, d так, чтобы короткие стороны одного прямоугольника образовывали с короткими сторонами второго прямоугольника заданный угол α.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-29",
    "task_order": 29,
    "title": "Точка и отрезок",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂, x₃, y₃. Известно, что точки (x₁,y₁) и (x₂,y₂) различны и определяют концы отрезка прямой на плоскости, точка (x₃,y₃) не принадлежит отрезку. Найти кратчайшее расстояние от точки до отрезка.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "cond",
    "topic_title": "Программирование условий",
    "topic_order": 1,
    "slug": "cond-30",
    "task_order": 30,
    "title": "Ход ферзем",
    "statement": "\tПоле шахматной доски определяется парой натуральных чисел: первое число - номер вертикали, второе - номер горизонтали (вертикали нумеруются слева направо, горизонтали - снизу вверх). Шахматная доска имеет размер 8x8. Даны натуральные числа i, j, k, l.\nОпределить, можно ли с поля (i, j) одним ходом ферзя попасть на поле (k, l). Если нет, то пояснить, как это можно сделать за два хода (указать поле, на которое приводит первый ход).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-1",
    "task_order": 1,
    "title": "Автоморфные числа",
    "statement": "\tАвтоморфными называются числа, которые содержатся в последних разрядах их квадрата, например\n\n\t\t5 = 25\n\t\t25 = 625\n\nНапишите программу для нахождения заданного количества автоморфных чисел.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "0 0 1 1 5 25"
        ]
      },
      {
        "position": 2,
        "input": "5",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "0 0 1 1 5 25 6 36 25 625"
        ]
      },
      {
        "position": 3,
        "input": "10",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "0 0 1 1 5 25 6 36 25 625 76 5776 376 141376 625 390625 9376 87909376 90625 8212890625"
        ]
      },
      {
        "position": 4,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 5,
        "input": "7",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "0 0 1 1 5 25 6 36 25 625 76 5776 376 141376"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-2",
    "task_order": 2,
    "title": "Простые числа",
    "statement": "\tВыпишите все простые числа, в интервале между 'a' и 'b'. Простым числом называется число, которое делится только на единицу и на само себя.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1 7",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 3 5 7"
        ]
      },
      {
        "position": 2,
        "input": "8 10",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "В интервале нет простых чисел"
        ]
      },
      {
        "position": 3,
        "input": "50 100",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "53 59 61 67 71 73 79 83 89 97"
        ]
      },
      {
        "position": 4,
        "input": "2 2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2"
        ]
      },
      {
        "position": 5,
        "input": "999980 1000000",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "999983"
        ]
      },
      {
        "position": 6,
        "input": "6 6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "В интервале нет простых чисел"
        ]
      },
      {
        "position": 7,
        "input": "-10 10",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 3 5 7"
        ]
      },
      {
        "position": 8,
        "input": "10 1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка",
          "2 3 5 7"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-3",
    "task_order": 3,
    "title": "Простые сомножители",
    "statement": "\tЛюбое число может быть единственным образом разложено на простые множители. Напишите программу для выполнения такого разложения.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "4",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 2"
        ]
      },
      {
        "position": 2,
        "input": "84",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 2 3 7"
        ]
      },
      {
        "position": 3,
        "input": "48",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 2 2 2 3"
        ]
      },
      {
        "position": 4,
        "input": "510510",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 3 5 7 11 13 17"
        ]
      },
      {
        "position": 5,
        "input": "169",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "13 13"
        ]
      },
      {
        "position": 6,
        "input": "101",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "101"
        ]
      },
      {
        "position": 7,
        "input": "0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-4",
    "task_order": 4,
    "title": "Сумма квадратов",
    "statement": "\tМожно ли заданное натуральное число M представить в виде суммы двух квадратов натуральных чисел? Напишите программу решения этой задачи.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "10",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 и 3"
        ]
      },
      {
        "position": 2,
        "input": "14",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя представить"
        ]
      },
      {
        "position": 3,
        "input": "34",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 и 5"
        ]
      },
      {
        "position": 4,
        "input": "32",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "4 и 4"
        ]
      },
      {
        "position": 5,
        "input": "2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 и 1"
        ]
      },
      {
        "position": 6,
        "input": "1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя представить"
        ]
      },
      {
        "position": 7,
        "input": "30",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Нельзя представить"
        ]
      },
      {
        "position": 8,
        "input": "8900",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "8 и 94",
          "34 и 88",
          "50 и 80"
        ]
      },
      {
        "position": 9,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-5",
    "task_order": 5,
    "title": "Парные простые числа",
    "statement": "\tПарными простыми числами называют два простых числа, разность которых равна двум, например: 3 и 5, 17 и 19.\nНапишите программу решения этой задачи.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 5"
        ]
      },
      {
        "position": 2,
        "input": "2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 5 5 7"
        ]
      },
      {
        "position": 3,
        "input": "10",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 5 5 7 11 13 17 19 29 31 41 43 59 61 71 73 101 103 107 109"
        ]
      },
      {
        "position": 4,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-6",
    "task_order": 6,
    "title": "Числа Мерсенна",
    "statement": "\tПростое число Мерсенна - это число, которое может быть представлено в виде: 2ᵖ-1, где p - тоже простое число. Напишите программу для нахождения n таких чисел.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 = 2^2 - 1"
        ]
      },
      {
        "position": 2,
        "input": "2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 = 2^2 - 1, 7 = 2^3 - 1"
        ]
      },
      {
        "position": 3,
        "input": "6",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 = 2^2 - 1, 7 = 2^3 - 1, 31 = 2^5 - 1, 127 = 2^7 - 1, 8191 = 2^13 - 1, 131071 = 2^17 - 1"
        ]
      },
      {
        "position": 4,
        "input": "9",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 = 2^2 - 1, 7 = 2^3 - 1, 31 = 2^5 - 1, 127 = 2^7 - 1, 8191 = 2^13 - 1, 131071 = 2^17 - 1, 524287 = 2^19 - 1, 2147483647 = 2^31 - 1, 2305843009213693951 = 2^61 - 1"
        ]
      },
      {
        "position": 5,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-7",
    "task_order": 7,
    "title": "Совершенные числа",
    "statement": "\tСовершенным числом называется целое число, которое равно сумме всех его сомножителей, за исключением самого этого числа. Напишите программу получения N совершенных чисел (N≥1).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "6 = 1 + 2 + 3"
        ]
      },
      {
        "position": 2,
        "input": "2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "6 = 1 + 2 + 3, 28 = 1 + 2 + 14 + 4 + 7"
        ]
      },
      {
        "position": 3,
        "input": "5",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "6 = 1 + 2 + 3, 28 = 1 + 2 + 14 + 4 + 7, 496 = 1 + 2 + 248 + 4 + 124 + 8 + 62 + 16 + 31, 8128 = 1 + 2 + 4064 + 4 + 2032 + 8 + 1016 + 16 + 508 + 32 + 254 + 64 + 127, 33550336 = 1 + 2 + 16775168 + 4 + 8387584 + 8 + 4193792 + 16 + 2096896 + 32 + 1048448 + 64 + 524224 + 128 + 262112 + 256 + 131056 + 512 + 65528 + 1024 + 32764 + 2048 + 16382 + 4096 + 8191"
        ]
      },
      {
        "position": 4,
        "input": "6",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "6 = 1 + 2 + 3, 28 = 1 + 2 + 14 + 4 + 7, 496 = 1 + 2 + 248 + 4 + 124 + 8 + 62 + 16 + 31, 8128 = 1 + 2 + 4064 + 4 + 2032 + 8 + 1016 + 16 + 508 + 32 + 254 + 64 + 127, 33550336 = 1 + 2 + 16775168 + 4 + 8387584 + 8 + 4193792 + 16 + 2096896 + 32 + 1048448 + 64 + 524224 + 128 + 262112 + 256 + 131056 + 512 + 65528 + 1024 + 32764 + 2048 + 16382 + 4096 + 8191, 8589869056 = 1 + 2 + 4294934528 + 4 + 2147467264 + 8 + 1073733632 + 16 + 536866816 + 32 + 268433408 + 64 + 134216704 + 128 + 67108352 + 256 + 33554176 + 512 + 16777088 + 1024 + 8388544 + 2048 + 4194272 + 4096 + 2097136 + 8192 + 1048568 + 16384 + 524284 + 32768 + 262142 + 65536 + 131071"
        ]
      },
      {
        "position": 5,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-8",
    "task_order": 8,
    "title": "Дружеские числа",
    "statement": "\tДва числа называют дружественными, если каждое из них равно сумме всех делителей другого, кроме самого этого числа. Например, 220 и 284 есть дружественные числа, так как делителями первого являются числа 1, 2, 4, 5, 10, 11, 20, 22, 44, 55 и 110, сумма которых равна 284, а делителями второго - числа 1, 2, 4, 71 и 142, которые в сумме дают 220. Напишите программу для отыскания заданного количества пар дружественных чисел.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "220 и 284"
        ]
      },
      {
        "position": 2,
        "input": "2",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "220 и 284, 1184 и 1210"
        ]
      },
      {
        "position": 3,
        "input": "9",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "220 и 284, 1184 и 1210, 2620 и 2924, 5020 и 5564, 6232 и 6368, 10744 и 10856, 12285 и 14595, 17296 и 18416, 63020 и 76084"
        ]
      },
      {
        "position": 4,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-9",
    "task_order": 9,
    "title": "Быстрая степень",
    "statement": "\tВозвести вещественное число A в целую положительную степень 'k' с выполнением следующих условий: стандартными функциями пользоваться нельзя; максимальное сокращение времени выполнения программы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "2 5",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "32"
        ]
      },
      {
        "position": 2,
        "input": "-2 5",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "-32"
        ]
      },
      {
        "position": 3,
        "input": "-4.5 8",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "168151"
        ]
      },
      {
        "position": 4,
        "input": "50 20",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "9.53674e+33"
        ]
      },
      {
        "position": 5,
        "input": "-45.324 15",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "-6.99719e+24"
        ]
      },
      {
        "position": 6,
        "input": "2 -1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 7,
        "input": "0 0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-10",
    "task_order": 10,
    "title": "Количество пятниц",
    "statement": "\tВычислить количество пятниц, приходящихся на 13-е числа столетия с номером n, где n - заданное натуральное число.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "20",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "172"
        ]
      },
      {
        "position": 2,
        "input": "1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "172"
        ]
      },
      {
        "position": 3,
        "input": "6",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "173"
        ]
      },
      {
        "position": 4,
        "input": "15",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "171"
        ]
      },
      {
        "position": 5,
        "input": "990",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "173"
        ]
      },
      {
        "position": 6,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-11",
    "task_order": 11,
    "title": "Гипотеза Симона о факториале",
    "statement": "\tПо гипотезе Симона только четыре факториала могут быть определены как произведение трех последовательных целых чисел. Вот два из них:\n\n\t4! = 2 × 3 × 4 = 24;\n\t5! = 4 × 5 × 6 = 120.\n\nНайдите еще два факториала. Определите количество таких факториалов и попытайтесь доказать неправильность предположения, что их только четыре.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "3! = 6 = 1 * 2 * 3"
        ]
      },
      {
        "position": 2,
        "input": "",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "6! = 720 = 8 * 9 * 10"
        ]
      },
      {
        "position": 3,
        "input": "",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3! = 6 = 1 * 2 * 3, 6! = 720 = 8 * 9 * 10, 4! = 24 = 2 * 3 * 4, 5! = 120 = 4 * 5 * 6",
          "3! = 6 = 1 * 2 * 3, 6! = 720 = 8 * 9 * 10"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-12",
    "task_order": 12,
    "title": "Числа Армстронга",
    "statement": "\tЧисло из 'n' цифр является числом Армстронга, если сумма его цифр, возведенных в n-ю степень, равна самому числу. Таким число является, например, число 153:\n\n\t153 = 1³ + 5³ + 3³.\n\nЧислом Армстронга из четырех цифр является 1634:\n\n\t1634 = 1⁴ + 6⁴ + 3⁴ + 4⁴.\n\nДаны два натуральных числа N₁ и N₂. Найдите все числа Армстронга из интервала [N₁, N₂]. Напишите эффективную программу.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1 3",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 2 3"
        ]
      },
      {
        "position": 2,
        "input": "150 160",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "153"
        ]
      },
      {
        "position": 3,
        "input": "1 200",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 2 3 4 5 6 7 8 9 153"
        ]
      },
      {
        "position": 4,
        "input": "100 500",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "153 370 371 407"
        ]
      },
      {
        "position": 5,
        "input": "100 120",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 6,
        "input": "1 1000000",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 2 3 4 5 6 7 8 9 153 370 371 407 1634 8208 9474 54748 92727 93084 548834"
        ]
      },
      {
        "position": 7,
        "input": "3 1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка",
          "1 2 3"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-13",
    "task_order": 13,
    "title": "Наибольший общий делитель",
    "statement": "\tАлгоритм Евклида нахождения наибольшего общего делителя (НОД) неотрицательных чисел основан на следующих свойствах этой величины: пусть m и n - целые неотрицательные числа, одновременно не равные нулю, и пусть m ≥ n. Тогда НОД чисел m и n равен НОД чисел n и k, где k - остаток от деления m на n. Если k = 0, то НОД чисел n и 0 равен n. Используя алгоритм Евклида, написать программу нахождения наибольшего общего делителя двух чисел.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "12 18",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "6"
        ]
      },
      {
        "position": 2,
        "input": "25 0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "25"
        ]
      },
      {
        "position": 3,
        "input": "48 18",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "6"
        ]
      },
      {
        "position": 4,
        "input": "100 100",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "100"
        ]
      },
      {
        "position": 5,
        "input": "1071 462",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "21"
        ]
      },
      {
        "position": 6,
        "input": "123456 7890",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "6"
        ]
      },
      {
        "position": 7,
        "input": "360 840",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "120"
        ]
      },
      {
        "position": 8,
        "input": "2147483647 2147483646",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1"
        ]
      },
      {
        "position": 9,
        "input": "999999 333333",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "333333"
        ]
      },
      {
        "position": 10,
        "input": "0 0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 11,
        "input": "-5 10",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-14",
    "task_order": 14,
    "title": "Сокращение дроби",
    "statement": "\tДаны натуральные числа m и n. Найти такие два натуральных числа p и q, которые не имеют общих делителей и удовлетворяют условию p/q = m/n.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "5 10",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1/2"
        ]
      },
      {
        "position": 2,
        "input": "12 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "3/1"
        ]
      },
      {
        "position": 3,
        "input": "7 13",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "7/13"
        ]
      },
      {
        "position": 4,
        "input": "100 25",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "4/1"
        ]
      },
      {
        "position": 5,
        "input": "1 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1/1"
        ]
      },
      {
        "position": 6,
        "input": "210 315",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "2/3"
        ]
      },
      {
        "position": 7,
        "input": "81 16",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "81/16"
        ]
      },
      {
        "position": 8,
        "input": "1 1000000",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1/1000000"
        ]
      },
      {
        "position": 9,
        "input": "5 0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 10,
        "input": "0 0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 11,
        "input": "0 5",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 12,
        "input": "-5 10",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-15",
    "task_order": 15,
    "title": "Сложные проценты",
    "statement": "\tПредположим, что сделан вклад 1000₽ на 55 лет с ежемесячной прибылью 1,5%. Напишите программу, определяющую прибыль по истечении каждого года, каждых пяти лет и суммарную прибыль за весь срок.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1000 1.5 55",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "1. 195.62"
        ]
      },
      {
        "position": 2,
        "input": "1000 1.5 55",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "1443.22"
        ]
      },
      {
        "position": 3,
        "input": "1000 1.5 55",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "42. 296962.75"
        ]
      },
      {
        "position": 4,
        "input": "1000 1.5 55",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "10938501.25"
        ]
      },
      {
        "position": 5,
        "input": "1000 1.5 55",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "1856735.84"
        ]
      },
      {
        "position": 6,
        "input": "256.56 2 8",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "1460.58"
        ]
      },
      {
        "position": 7,
        "input": "256.56 2 8",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "7. 286.37"
        ]
      },
      {
        "position": 8,
        "input": "56000 2.75 20",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "1. 21547.89"
        ]
      },
      {
        "position": 9,
        "input": "56000 2.75 20",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "1166971.26"
        ]
      },
      {
        "position": 10,
        "input": "56000 2.75 20",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "37599408.08"
        ]
      },
      {
        "position": 11,
        "input": "-10 1 1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 12,
        "input": "1 -10 1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 13,
        "input": "1 1 -10",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-16",
    "task_order": 16,
    "title": "Сумма трех квадратов",
    "statement": "\tДано натуральное число n. Можно ли представить его в виде суммы трех квадратов натуральных чисел? Если можно, то указать все различные тройки x, y, z таких натуральных чисел, что n = x² + y² + z².",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "101",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 6 8 2 4 9 4 6 7"
        ]
      },
      {
        "position": 2,
        "input": "7",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Нельзя представить"
        ]
      },
      {
        "position": 3,
        "input": "14",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 2 3"
        ]
      },
      {
        "position": 4,
        "input": "3",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 1 1"
        ]
      },
      {
        "position": 5,
        "input": "2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Нельзя представить"
        ]
      },
      {
        "position": 6,
        "input": "27",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3 3 3 1 1 5"
        ]
      },
      {
        "position": 7,
        "input": "18",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 1 4"
        ]
      },
      {
        "position": 8,
        "input": "100",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Нельзя представить"
        ]
      },
      {
        "position": 9,
        "input": "5345",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 21 70 4 48 55 6 50 53 8 41 60 10 22 69 10 42 59 11 18 70 15 32 64 27 46 50 28 31 60 32 36 55"
        ]
      },
      {
        "position": 10,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-17",
    "task_order": 17,
    "title": "Простые делители",
    "statement": "\tДано натуральное число n. Получить все простые делители этого числа.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "6",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 3"
        ]
      },
      {
        "position": 2,
        "input": "8",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2"
        ]
      },
      {
        "position": 3,
        "input": "3",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3"
        ]
      },
      {
        "position": 4,
        "input": "1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 5,
        "input": "34",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 17"
        ]
      },
      {
        "position": 6,
        "input": "84",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 3 7"
        ]
      },
      {
        "position": 7,
        "input": "6764",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 19 89"
        ]
      },
      {
        "position": 8,
        "input": "68768758",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "2 23 1494973"
        ]
      },
      {
        "position": 9,
        "input": "0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-18",
    "task_order": 18,
    "title": "Оптимальный раскро",
    "statement": "\tДаны натуральные числа n и m, которые определяют стороны прямоугольника. На сколько квадратов, стороны которых выражены также натуральными числами, можно разрезать данные прямоугольник, если от него каждый раз отрезать квадрат максимальной площади?",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "5 3",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "3x3 2x2 1x1 1x1 4"
        ]
      },
      {
        "position": 2,
        "input": "13 5",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "5x5 5x5 3x3 2x2 1x1 1x1 6"
        ]
      },
      {
        "position": 3,
        "input": "8 8",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "8x8"
        ]
      },
      {
        "position": 4,
        "input": "12 4",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "4x4 4x4 4x4 3"
        ]
      },
      {
        "position": 5,
        "input": "11 40",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "11x11 11x11 11x11 7x7 4x4 3x3 1x1 1x1 1x1 9"
        ]
      },
      {
        "position": 6,
        "input": "-5 4",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 7,
        "input": "5 -4",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-19",
    "task_order": 19,
    "title": "Сумма цифр",
    "statement": "\tСостаить программу вывода всех десятичных чисел из интервала от N₁ до N₂ (N₁ и N₂ - натуральные числа), сумма цифр которых равна заданному натуральному числу.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1 10 1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 10"
        ]
      },
      {
        "position": 2,
        "input": "1 20 6",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "6 15"
        ]
      },
      {
        "position": 3,
        "input": "100 200 13",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "139 148 157 166 175 184 193"
        ]
      },
      {
        "position": 4,
        "input": "1 1000 1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 10 100 1000"
        ]
      },
      {
        "position": 5,
        "input": "1 1000 50",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 6,
        "input": "10 1 1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка",
          "1 10"
        ]
      },
      {
        "position": 7,
        "input": "-5 10",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 8,
        "input": "1 10 -5",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-20",
    "task_order": 20,
    "title": "Сумма четырех квадратов",
    "statement": "\tИзвестно, что любое натуральное число можно представить в виде суммы не более чем четырех квадратов натуральных чисел или, что то же самое, в виде суммы четырех квадратов неотрицательных целых чисел (теорема Лагранжа). Дано натуральное число n; указать такие неотрицательные числа a, b, c, d, что n = a² + b² + c² + d².",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1",
        "comparison_kind": "alic_four_squares",
        "expected_outputs": [
          "1"
        ]
      },
      {
        "position": 2,
        "input": "15",
        "comparison_kind": "alic_four_squares",
        "expected_outputs": [
          "15"
        ]
      },
      {
        "position": 3,
        "input": "2",
        "comparison_kind": "alic_four_squares",
        "expected_outputs": [
          "2"
        ]
      },
      {
        "position": 4,
        "input": "3",
        "comparison_kind": "alic_four_squares",
        "expected_outputs": [
          "3"
        ]
      },
      {
        "position": 5,
        "input": "23",
        "comparison_kind": "alic_four_squares",
        "expected_outputs": [
          "23"
        ]
      },
      {
        "position": 6,
        "input": "79",
        "comparison_kind": "alic_four_squares",
        "expected_outputs": [
          "79"
        ]
      },
      {
        "position": 7,
        "input": "1000",
        "comparison_kind": "alic_four_squares",
        "expected_outputs": [
          "1000"
        ]
      },
      {
        "position": 8,
        "input": "-5",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-21",
    "task_order": 21,
    "title": "Сумма делителей",
    "statement": "\tНайти натуральное число от 1 до 10000 с максимальной суммой делителей.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-22",
    "task_order": 22,
    "title": "Взаимно простые числа",
    "statement": "\tДано натуральное число n. Получить все натуральные числа, меньшие n и взаимно простые с ним, т.е. не имеющие с ним общих делителей.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-23",
    "task_order": 23,
    "title": "Взаимно простые делители",
    "statement": "\tДаны целые числа p и q. Получить все делители числа q, взаимно простые с p, т.е. не имеющие с p общих делителей.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-24",
    "task_order": 24,
    "title": "Сумма кубов двух чисел",
    "statement": "\tНайти наименьшее натуральное число n, которое можно представить двумя различными способами в виде суммы кубов двух натуральных чисел x³ + y³ (x≥y).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-25",
    "task_order": 25,
    "title": "Число на естественном языке",
    "statement": "\tНапишите программу, которая читает целое положительное число в десятичном представлении, а на выходе выдает это же число в десятичном представлении на естественном языке, например:\n\t1732 - одна тысяча семьсот тридцать два.\n\nЧисло не должно превышать диапазон длинного целого.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-26",
    "task_order": 26,
    "title": "Общие делители",
    "statement": "\tДаны целые числа m, n (m≠0, n≠0). Получить все их общие делители (положительные и отрицательные).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-27",
    "task_order": 27,
    "title": "Различные цифры",
    "statement": "\tНапечатать все четырехзначные натуральные числа, в десятичной записи которых нет двух одинаковых цифр.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-28",
    "task_order": 28,
    "title": "Натуральные общие кратные",
    "statement": "\tДаны натуральные числа m, n. Получить все их натуральные общие кратные, меньшие m×n.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "loop",
    "topic_title": "Циклические задачи",
    "topic_order": 2,
    "slug": "loop-29",
    "task_order": 29,
    "title": "Натуральные делители",
    "statement": "\tДано натуральное число n. Получить все его натуральные делители.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-1",
    "task_order": 1,
    "title": "Улитка",
    "statement": "\tВвести число n и заполнить двумерный массив размера n×n числами 1, 2, 3, ... по спирали (см. рис. 22).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 8 9 4 7 6 5"
        ]
      },
      {
        "position": 2,
        "input": "4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 4 12 13 14 5 11 16 15 6 10 9 8 7"
        ]
      },
      {
        "position": 3,
        "input": "5",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 4 5 16 17 18 19 6 15 24 25 20 7 14 23 22 21 8 13 12 11 10 9"
        ]
      },
      {
        "position": 4,
        "input": "6",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 4 5 6 20 21 22 23 24 7 19 32 33 34 25 8 18 31 36 35 26 9 17 30 29 28 27 10 16 15 14 13 12 11"
        ]
      },
      {
        "position": 5,
        "input": "1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1"
        ]
      },
      {
        "position": 6,
        "input": "2",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 4 3"
        ]
      },
      {
        "position": 7,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-2",
    "task_order": 2,
    "title": "Слияние двух массивов",
    "statement": "\tДаны два числа m и n и два упорядоченных по неубыванию массива A[1]≤A[2]≤...≤A[m] и B[1]≤B[2]≤...≤B[n]. Образовать из элементов этих массивов новый массив C, также упорядоченный по неубыванию: C[1]≤C[2]≤...≤C[m+n].",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 2 1 3 5 2 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 4 5"
        ]
      },
      {
        "position": 2,
        "input": "4 4 2 2 3 3 1 2 3 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 2 2 3 3 3 4"
        ]
      },
      {
        "position": 3,
        "input": "0 5 1 2 3 4 5",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 4 5"
        ]
      },
      {
        "position": 4,
        "input": "4 0 10 20 30 40",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "10 20 30 40"
        ]
      },
      {
        "position": 5,
        "input": "1 1 5 3",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "3 5"
        ]
      },
      {
        "position": 6,
        "input": "3 4 -5 -2 1 -3 0 2 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "-5 -3 -2 0 1 2 4"
        ]
      },
      {
        "position": 7,
        "input": "4 4 1 1 2 2 3 3 4 5",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 1 2 2 3 3 4 5"
        ]
      },
      {
        "position": 8,
        "input": "5 1 -1.9 2.1 4.95 5 6.888 3",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "-1.9 2.1 3 4.95 5 6.888"
        ]
      },
      {
        "position": 9,
        "input": "-1 2 1 2",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-3",
    "task_order": 3,
    "title": "Поиск элементов массива в матрице",
    "statement": "\tМассив чисел A[m][n] упорядочен по неубыванию по строкам и по столбцам, т.е. элементы в строках расположены таким образом, что A[i,1]≤A[i,2]≤...≤A[i,n] (i=1,...,m), а в столбцах соответсвенно A[i,j]≤A[2,j]≤...≤A[m,j] (j=1,...,n). Имеется массив X[m]. Для каждого элемента массива X найти равный ему элемент массива A и напечатать его индексы. Для того элемента массива X, равного которому в массиве A не окажется, напечатать соответствующее сообщение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 3 1 3 5 2 4 6 5 7 9 3 6 11",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "3: A[1][2] 6: A[2][3] 11: не найден"
        ]
      },
      {
        "position": 2,
        "input": "3 3 1 2 2 2 3 4 4 5 6 2 4 6",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "2: A[1][2] A[1][3] A[2][1] 4: A[2][3] A[3][1] 6: A[3][3]"
        ]
      },
      {
        "position": 3,
        "input": "4 4 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 3 7 11 15",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "3: A[1][3] 7: A[2][3] 11: A[3][3] 15: A[4][3]"
        ]
      },
      {
        "position": 4,
        "input": "3 3 1 2 3 4 5 6 7 8 9 10 11 12",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "10: не найден 11: не найден 12: не найден"
        ]
      },
      {
        "position": 5,
        "input": "4 5 -5.5 0 0 0 0 0 5.5 5.5 5.5 5.5 6 6 6 6 6 7.22 9.81 9.81 15 85 -5.5 9.81 40 85",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "-5.5: A[1][1] 9.81: A[4][2] A[4][3] 40: не найден 85: A[4][5]"
        ]
      },
      {
        "position": 6,
        "input": "-1 3",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-4",
    "task_order": 4,
    "title": "Шифровальная решетка",
    "statement": "\tОдин из способов шифровки текста заключается в использовании шифровальной решетки. Решетка - это клетчатый квадрат размером 10×10 клеток, некоторые клетки вырезаны. Суть шифровки состоит в том, что решетка накладывается на лист и в прорези поочередно вписываются буквы текста, затем решетка поворачивается на 90°, и в прорези снова вписывается текст. И так четыре раза. Решетку можно изображать квадратной матрицей порядка 10 из нулей и единиц (нуль изображает прорезь). Доказано, что матрица [aᵢⱼ] ᵢ₌₁,…,₁₀; ⱼ₌₁,…,₁₀ может служить ключом шифра, если из элементов aᵢⱼ, aⱼ‚₍₁₀₋ᵢ₊₁₎, a₍₁₀₋ⱼ₊₁₎‚ᵢ, a₍₁₀₋ᵢ₊₁₎‚₍₁₀₋ⱼ₊₁₎ в точности один равен нулю.\n\n\tНаписать программу составления шифровальной решетки.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "",
        "comparison_kind": "alic_rotating_lattice",
        "expected_outputs": [
          ""
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-5",
    "task_order": 5,
    "title": "Сортировка массива",
    "statement": "\tДан массив, содержащий n элементов. Требуется отсортировать элементы массива в порядке возрастания, отбрасывая при этом все повторяющиеся значения. Количество элементов в массиве после сортировки должно быть скорректировано.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "5 5 3 3 8 6",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "3 5 6 8"
        ]
      },
      {
        "position": 2,
        "input": "10 5 3 8 3 9 1 5 7 8 2",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 5 7 8 9"
        ]
      },
      {
        "position": 3,
        "input": "6 4 4 4 4 4 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "4"
        ]
      },
      {
        "position": 4,
        "input": "7 10 20 30 40 50 60 70",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "10 20 30 40 50 60 70"
        ]
      },
      {
        "position": 5,
        "input": "10 -5 3 -2 0 -5 7 -2 1.7 3 -5.2",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "-5.2 -5 -2 0 1.7 3 7"
        ]
      },
      {
        "position": 6,
        "input": "8 1 1 2 2 3 3 4 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 2 3 4"
        ]
      },
      {
        "position": 7,
        "input": "9 9 9 8 7 7 6 5 5 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "4 5 6 7 8 9"
        ]
      },
      {
        "position": 8,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-6",
    "task_order": 6,
    "title": "Различные элементы массива",
    "statement": "\tДан массив, содержащий не более 100 целых чисел. Вывести на экран все различные элементы массива и определить их количество (повторяющиеся элементы выводить и считать один раз). Если повторяющихся элементов нет, вывести соответствующее сообщение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "6 5 2 3 2 5 1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "1 2 3 5 4"
        ]
      },
      {
        "position": 2,
        "input": "5 10 20 30 40 50",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "10 20 30 40 50 Повторяющихся элементов нет"
        ]
      },
      {
        "position": 3,
        "input": "6 7 7 7 7 7 7",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "7 1"
        ]
      },
      {
        "position": 4,
        "input": "7 -3 5 -2 -3 0 5 4",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "-3 -2 0 4 5 5"
        ]
      },
      {
        "position": 5,
        "input": "10 90 91 92 -11 93 94 95 96 97 98",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "90 91 92 -11 93 94 95 96 97 98 Повторяющихся элементов нет"
        ]
      },
      {
        "position": 6,
        "input": "100 5 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "4 5 2"
        ]
      },
      {
        "position": 7,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 8,
        "input": "102",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-7",
    "task_order": 7,
    "title": "Повернуть массив",
    "statement": "\tДано натуральное число n, массив целых чисел размера n×n. Преобразовать массив, осуществив поворот элементов вокруг его центра на 90° против часовой стрелки.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 1 2 3 4 5 6 7 8 9",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "3 6 9 2 5 8 1 4 7"
        ]
      },
      {
        "position": 2,
        "input": "2 1 2 3 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "2 4 1 3"
        ]
      },
      {
        "position": 3,
        "input": "4 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "4 8 12 16 3 7 11 15 2 6 10 14 1 5 9 13"
        ]
      },
      {
        "position": 4,
        "input": "1 42",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "42"
        ]
      },
      {
        "position": 5,
        "input": "3 76 763473 -213 23774 222 -42 33 33 0",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "-213 -42 0 763473 222 33 76 23774 33"
        ]
      },
      {
        "position": 6,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-8",
    "task_order": 8,
    "title": "Коэффициенты многочлена",
    "statement": "\tДаны натуральное число n и вещественные числа a₁,a₂,...,aₙ. Найти коэффициенты многочлена (x-a₁)•(x-a₂)•...•(x-aₙ).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1 5",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c1 = 1 c0 = -5"
        ]
      },
      {
        "position": 2,
        "input": "2 1 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c2 = 1 c1 = -5 c0 = 4"
        ]
      },
      {
        "position": 3,
        "input": "3 -2 -3 -4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c3 = 1 c2 = 9 c1 = 26 c0 = 24"
        ]
      },
      {
        "position": 4,
        "input": "4 0 1 -1 2",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c4 = 1 c3 = -2 c2 = -1 c1 = 2 c0 = 0"
        ]
      },
      {
        "position": 5,
        "input": "5 0.5 -1.5 2.5 4 6.5",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c5 = 1 c4 = -12 c3 = 38.5 c2 = -3 c1 = -104.188 c0 = 48.75"
        ]
      },
      {
        "position": 6,
        "input": "6 2 2 2 2 2 2",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c6 = 1 c5 = -12 c4 = 60 c3 = -160 c2 = 240 c1 = -192 c0 = 64"
        ]
      },
      {
        "position": 7,
        "input": "0 1",
        "comparison_kind": "numeric_multiset",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 8,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-9",
    "task_order": 9,
    "title": "Произведение многочленов",
    "statement": "\tПо заданным коэффициентам многочлена n-й степени A(x) и многочлен m-й степени B(x) определить коэффициенты многочлена C(x)=A(x)+B(x).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "1 -5 1 1 4 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c2 = 1 c1 = -1 c0 = -20"
        ]
      },
      {
        "position": 2,
        "input": "0 5 0 3",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c0 = 15"
        ]
      },
      {
        "position": 3,
        "input": "2 1 -3 2 1 2 3",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c3 = 6 c2 = -5 c1 = -3 c0 = 2"
        ]
      },
      {
        "position": 4,
        "input": "3 1 0 -2 1 0 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c3 = 1 c2 = -2 c1 = 0 c0 = 1"
        ]
      },
      {
        "position": 5,
        "input": "3 4 3 2 1 3 1 1 1 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c6 = 1 c5 = 3 c4 = 6 c3 = 10 c2 = 9 c1 = 7 c0 = 4"
        ]
      },
      {
        "position": 6,
        "input": "2 -4 3 1 0 0",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c2 = 0 c1 = 0 c0 = 0"
        ]
      },
      {
        "position": 7,
        "input": "2 -2 1.5 0.5 1 -0.75 0.25",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c3 = 0.125 c2 = 0 c1 = -1.625 c0 = 1.5"
        ]
      },
      {
        "position": 8,
        "input": "5 6 5 4 3 2 1 3 4 3 2 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "c8 = 1 c7 = 4 c6 = 10 c5 = 20 c4 = 30 c3 = 40 c2 = 43 c1 = 38 c0 = 24"
        ]
      },
      {
        "position": 9,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 10,
        "input": "1 1 2 -1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-10",
    "task_order": 10,
    "title": "Вычисление факториала большого числа",
    "statement": "\tНаписать программу, которая вычисляла бы факториал заданного большого числа, например 500, и результат вычислений с точностью до единицы выводила на экран.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "20",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "2432902008176640000"
        ]
      },
      {
        "position": 2,
        "input": "30",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "265252859812191058636308480000000"
        ]
      },
      {
        "position": 3,
        "input": "40",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "815915283247897734345611269596115894272000000000"
        ]
      },
      {
        "position": 4,
        "input": "100",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "93326215443944152681699238856266700490715968264381621468592963895217599993229915608941463976156518286253697920827223758251185210916864000000000000000000000000"
        ]
      },
      {
        "position": 5,
        "input": "500",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1220136825991110068701238785423046926253574342803192842192413588385845373153881997605496447502203281863013616477148203584163378722078177200480785205159329285477907571939330603772960859086270429174547882424912726344305670173270769461062802310452644218878789465754777149863494367781037644274033827365397471386477878495438489595537537990423241061271326984327745715546309977202781014561081188373709531016356324432987029563896628911658974769572087926928871281780070265174507768410719624390394322536422605234945850129918571501248706961568141625359056693423813008856249246891564126775654481886506593847951775360894005745238940335798476363944905313062323749066445048824665075946735862074637925184200459369692981022263971952597190945217823331756934581508552332820762820023402626907898342451712006207714640979456116127629145951237229913340169552363850942885592018727433795173014586357570828355780158735432768888680120399882384702151467605445407663535984174430480128938313896881639487469658817504506926365338175055478128640000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
        ]
      },
      {
        "position": 6,
        "input": "1000",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "402387260077093773543702433923003985719374864210714632543799910429938512398629020592044208486969404800479988610197196058631666872994808558901323829669944590997424504087073759918823627727188732519779505950995276120874975462497043601418278094646496291056393887437886487337119181045825783647849977012476632889835955735432513185323958463075557409114262417474349347553428646576611667797396668820291207379143853719588249808126867838374559731746136085379534524221586593201928090878297308431392844403281231558611036976801357304216168747609675871348312025478589320767169132448426236131412508780208000261683151027341827977704784635868170164365024153691398281264810213092761244896359928705114964975419909342221566832572080821333186116811553615836546984046708975602900950537616475847728421889679646244945160765353408198901385442487984959953319101723355556602139450399736280750137837615307127761926849034352625200015888535147331611702103968175921510907788019393178114194545257223865541461062892187960223838971476088506276862967146674697562911234082439208160153780889893964518263243671616762179168909779911903754031274622289988005195444414282012187361745992642956581746628302955570299024324153181617210465832036786906117260158783520751516284225540265170483304226143974286933061690897968482590125458327168226458066526769958652682272807075781391858178889652208164348344825993266043367660176999612831860788386150279465955131156552036093988180612138558600301435694527224206344631797460594682573103790084024432438465657245014402821885252470935190620929023136493273497565513958720559654228749774011413346962715422845862377387538230483865688976461927383814900140767310446640259899490222221765904339901886018566526485061799702356193897017860040811889729918311021171229845901641921068884387121855646124960798722908519296819372388642614839657382291123125024186649353143970137428531926649875337218940694281434118520158014123344828015051399694290153483077644569099073152433278288269864602789864321139083506217095002597389863554277196742822248757586765752344220207573630569498825087968928162753848863396909959826280956121450994871701244516461260379029309120889086942028510640182154399457156805941872748998094254742173582401063677404595741785160829230135358081840096996372524230560855903700624271243416909004153690105933983835777939410970027753472000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
        ]
      },
      {
        "position": 7,
        "input": "0",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "1"
        ]
      },
      {
        "position": 8,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-11",
    "task_order": 11,
    "title": "Повторяющиеся элементы",
    "statement": "\tПусть имеется большая прямоугольная матрица, некоторые столбцы которой повторяются. Разбработайте такой способ представления матрицы в памяти компьютера, чтобы одинаковые столбцы запоминались не более одного раза. Напишите программу, которая обеспечивает ввод исходной матрицы, запоминание ее в сжатом формате, вывод матрицы как в сжатом, так и в развернутом виде.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-12",
    "task_order": 12,
    "title": "Латинский квадрат",
    "statement": "\tЛатинским квадратом порядка n называется квадратная матрица размера n×n, каждая строка и каждый столбец которой содержит все целые числа от 1 до n. Напишите программу, определяющую, является ли заданная матрица латинским квадратом.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 1 2 3 2 3 1 3 1 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Латинский квадрат"
        ]
      },
      {
        "position": 2,
        "input": "3 1 2 3 2 2 1 3 1 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не латинский квадрат"
        ]
      },
      {
        "position": 3,
        "input": "3 1 2 3 2 3 1 1 3 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не латинский квадрат"
        ]
      },
      {
        "position": 4,
        "input": "2 1 2 2 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Латинский квадрат"
        ]
      },
      {
        "position": 5,
        "input": "2 1 1 2 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не латинский квадрат"
        ]
      },
      {
        "position": 6,
        "input": "4 1 2 3 4 2 1 4 3 3 4 1 2 4 3 2 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Латинский квадрат"
        ]
      },
      {
        "position": 7,
        "input": "4 1 2 3 4 5 1 4 3 3 4 1 2 4 3 2 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не латинский квадрат"
        ]
      },
      {
        "position": 8,
        "input": "5 1 2 3 4 5 2 3 4 5 1 3 4 5 1 2 4 5 1 2 3 5 1 2 3 4",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Латинский квадрат"
        ]
      },
      {
        "position": 9,
        "input": "3 1 2 3 2 0 1 3 1 2",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не латинский квадрат"
        ]
      },
      {
        "position": 10,
        "input": "3 1 2 3 2 1 3 3 2 1",
        "comparison_kind": "text_equals_folded",
        "expected_outputs": [
          "Не латинский квадрат"
        ]
      },
      {
        "position": 11,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-13",
    "task_order": 13,
    "title": "Седловая точка",
    "statement": "\tЭлемент матрицы называется седловой точкой, если он является наименьшим в своей строке и одновременно наибольшим в своем столбце или, наоборот, является наибольшим в своей строке и наименьшим в своем столбце. Для заданной целочисленной матрицы размера M×N напечатать индексы всех ее седловых точек.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 3 5 6 7 4 5 6 3 8 9",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 1 2 3"
        ]
      },
      {
        "position": 2,
        "input": "3 3 1 2 3 4 1 2 3 10 8",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          ""
        ]
      },
      {
        "position": 3,
        "input": "4 4 5 8 91 24 4 22 43 8 -1 4 -23 0 113 23 44 -14",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "3 2"
        ]
      },
      {
        "position": 4,
        "input": "2 4 1 2 3 4 5 6 7 8",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 4 2 1"
        ]
      },
      {
        "position": 5,
        "input": "3 3 5 5 5 5 5 5 5 5 5",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 1 1 2 1 3 2 1 2 2 2 3 3 1 3 2 3 3"
        ]
      },
      {
        "position": 6,
        "input": "1 1 42",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 1"
        ]
      },
      {
        "position": 7,
        "input": "2 4 1 2 3 4 -5 6 7 8",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 1 1 4"
        ]
      },
      {
        "position": 8,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 9,
        "input": "2 -1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-14",
    "task_order": 14,
    "title": "Преобразование матрицы 1",
    "statement": "\tНазовем допустимым преобразованием матрицы перестановку двух соседних строк или двух соседних столбцов. Дана действительная квадратная матрица порядка n. С помощью допустимых преобразований добиться того, чтобы элемент матрицы, обладающий наименьшим значением, располагался в правом нижнем углу матрицы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 1 2 3 4 5 6 7 8 9",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "5 6 4 8 9 7 2 3 1"
        ]
      },
      {
        "position": 2,
        "input": "4 1 5 9 13 2 6 -2 14 3 7 11 15 4 8 12 16",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 5 13 9 3 7 15 11 4 8 16 12 2 6 14 -2"
        ]
      },
      {
        "position": 3,
        "input": "3 8 3 5 2 6 4 1 9 7",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "3 5 8 6 4 2 9 7 1"
        ]
      },
      {
        "position": 4,
        "input": "3 7 4 1 8 5 2 9 6 3",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "8 5 2 9 6 3 7 4 1"
        ]
      },
      {
        "position": 5,
        "input": "5 3.14 2.71 1.41 1.73 0.57 4.25 -5.12 6.78 -2.22 3.33 -7.89 8.45 9.01 4.56 5.67 6.54 7.23 -3.45 8.91 2.34 9.87 1.23 4.78 5.89 6.12",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "2.71 1.41 1.73 0.57 3.14 -5.12 6.78 -2.22 3.33 4.25 7.23 -3.45 8.91 2.34 6.54 1.23 4.78 5.89 6.12 9.87 8.45 9.01 4.56 5.67 -7.89"
        ]
      },
      {
        "position": 6,
        "input": "3 12 23 34 22 33 44 1 2 0",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "12 23 34 22 33 44 1 2 0"
        ]
      },
      {
        "position": 7,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-15",
    "task_order": 15,
    "title": "Преобразование матрицы 2",
    "statement": "\tНазовем допустимым преобразованием матрицы смещение строк матрицы на одну снизу вверх и столбцов на один справа налево, при этом первая строка опускается вниз, а первый столбец становится последним. Дана действительная квадратная матрица порядка n. С помощью допустимых преобразований добиться того, чтобы элемент матрицы, обладающий наименьшим значением, располагался в левом верхнем углу матрицы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 9 8 7 6 5 4 3 2 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 3 2 7 9 8 4 6 5"
        ]
      },
      {
        "position": 2,
        "input": "3 1 4 7 2 5 8 3 6 9",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 4 7 2 5 8 3 6 9"
        ]
      },
      {
        "position": 3,
        "input": "3 5 8 2 4 9 7 5 6 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 5 6 2 5 8 7 4 9"
        ]
      },
      {
        "position": 4,
        "input": "3 10 20 30 40 -5 60 70 80 90",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "-5 60 40 80 90 70 20 30 10"
        ]
      },
      {
        "position": 5,
        "input": "4 3.1 5.2 7.3 9.4 2.2 4.3 6.4 8.5 1.1 3.2 5.3 7.4 0.5 2.3 4.4 6.6",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "0.5 2.3 4.4 6.6 3.1 5.2 7.3 9.4 2.2 4.3 6.4 8.5 1.1 3.2 5.3 7.4"
        ]
      },
      {
        "position": 6,
        "input": "3 3 2 1 4 5 6 7 8 9",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 3 2 6 4 5 9 7 8"
        ]
      },
      {
        "position": 7,
        "input": "3 3 2 6 4 5 8 1 8 7",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "1 8 7 3 2 6 4 5 8"
        ]
      },
      {
        "position": 8,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-16",
    "task_order": 16,
    "title": "\"Счастливые\" билеты",
    "statement": "\tПодсчитать количество \"счастливых\" шестизначных автобусных билетов, т.е. таких, в номерах которых сумма трех первых цифр равна сумме трех последних. Воспользоваться тем, что число \"счастливых\" билетов равно S₀²+S₁²+...+S₂₇², где Sᵢ - количество чисел от 0 до 999, сумма цифр которых равна i (i=0,1,2,...,27).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "55252 S[0] = 1 S[1] = 3 S[2] = 6 S[3] = 10 S[4] = 15 S[5] = 21 S[6] = 28 S[7] = 36 S[8] = 45 S[9] = 55 S[10] = 63 S[11] = 69 S[12] = 73 S[13] = 75 S[14] = 75 S[15] = 73 S[16] = 69 S[17] = 63 S[18] = 55 S[19] = 45 S[20] = 36 S[21] = 28 S[22] = 21 S[23] = 15 S[24] = 10 S[25] = 6 S[26] = 3 S[27] = 1"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-17",
    "task_order": 17,
    "title": "Центр тяжести",
    "statement": "\tСистема из n материальных точек в пространстве задана с помощью последовательности действительных чисел x₁, y₁, z₁, p₁, x₂, y₂, z₂, p₂, ..., xₙ, yₙ, zₙ, pₙ, где xᵢ, yᵢ, zᵢ - координаты i-й точки, а pᵢ - ее вес (i=1,2,...,n). Получить координаты центра тяжести системы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": [
      {
        "position": 1,
        "input": "3 0 0 0 1 4 0 0 1 8 0 0 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "x = 4 y = 0 z = 0"
        ]
      },
      {
        "position": 2,
        "input": "2 0 0 0 1 10 0 0 3",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "x = 7.5 y = 0 z = 0"
        ]
      },
      {
        "position": 3,
        "input": "1 1 2 3 4",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "x = 1 y = 2 z = 3"
        ]
      },
      {
        "position": 4,
        "input": "2 1 2 3 4 5 6 7 8",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "x = 3.66667 y = 4.66667 z = 5.66667"
        ]
      },
      {
        "position": 5,
        "input": "3 0 0 0 100 100 0 0 1 0 100 0 1",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "x = 0.980392 y = 0.980392 z = 0"
        ]
      },
      {
        "position": 6,
        "input": "6 23 2.4 4 756 5.5 77 2345 9 63 72 0.5 6367 12 34 56 78 1 2 3 4 9 8 7 6",
        "comparison_kind": "numeric_sequence",
        "expected_outputs": [
          "x = 58.1098 y = 64.216 z = 4.39536"
        ]
      },
      {
        "position": 7,
        "input": "-1",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      },
      {
        "position": 8,
        "input": "2 1 2 3 0 4 5 6 0",
        "comparison_kind": "text_contains_folded",
        "expected_outputs": [
          "Ошибка"
        ]
      }
    ]
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-18",
    "task_order": 18,
    "title": "Пересекающиеся окружности",
    "statement": "\tДаны натуральные числа x₁,y₁,r₁,...,xₙ,yₙ,rₙ, которые задают последовательность окружностей так, что xᵢ, yᵢ - координаты центра, а rᵢ - радиус i-й окружности (i=1,...,n). Определить попарно номера окружностей, которые имеют хотя бы одну общую точку, и сколько таких пар насчитывается в последовательности.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-19",
    "task_order": 19,
    "title": "Футбольный чемпионат",
    "statement": "\tТаблица футбольного чемпионата задана квадратной матрицей порядка n, в которой все элементы, принадлежащие главной диагонали, равны нулю, а каждый элемент, не принадлежащий главной диагонали, равен 2, 1 или 0 (т.е. числу очков, набранных в игре: 2-выигрыш, 1-ничья, 0-проигрыш). Определить места, занятые командами в чемпионате.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-20",
    "task_order": 20,
    "title": "Фигура из квадратов",
    "statement": "\tДаны действительные числа a₁, b₁, c₁, a₂, b₂, c₂,...,aₙ, bₙ, cₙ. Это последовательность определяет на плоскости n квадратов со сторонами, параллельными осям: aᵢ, bᵢ - координаты центра квадрата, cᵢ - длина его стороны (i=1,...,n). Определить площадь фигуры, образованной всеми квадратами.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-21",
    "task_order": 21,
    "title": "Прямоугольники в квадрате",
    "statement": "\tНа квадратном клетчатом листе бумаги размером 100×100 клеток нарисовано несколько прямоугольников. Каждый прямоугольник состоит из целых клеток, различные прямоугольники не накладываются друг на друга и не соприкасаются.\n\t\n\tЗадан массив размером 100×100, в котором элемент A[i,j]=1, если клетка [i,j] принадлежит какому-лтбо прямоугольнику, и A[i,j]=0 в противном случае. Написать программу, которая сосчитает и напечатает число прямоугольников.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-22",
    "task_order": 22,
    "title": "Число во всех строках",
    "statement": "\tЗадан целочисленный массив A[m][n]. Каждая строка массива упорядочена по неубыванию, то есть A[i,1]≤A[i,2]≤... при всех i=1,...,m. Найти и напечатать число, встречающееся во всех строках, если такого числа не окажется, напечатать соответствующее сообщение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-23",
    "task_order": 23,
    "title": "Непересекающиеся окружности",
    "statement": "\tОкружность на плоскости однозначно может быть определена координатами ее центра (x, y) и радиусом r. Пусть заданы соответсвующие характеристики нескольких окружностей x₁, y₁, r₁, x₂, y₂, r₂,..., xₙ, yₙ, rₙ. Найти среди этих окружностей все уединенные окружности т.е. такие, которые не имеют общих точек ни с одной из остальных окружностей, не лежат целиком внутри и не заключают в себе какой-либо другой окружности.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-24",
    "task_order": 24,
    "title": "Поиск ближайшего среднего арифметического",
    "statement": "\tДаны натуральное число n и действительные числа x, y₁,...,yₙ. В последовательности y₁,...,yₙ найти два члена, среднее арифметическое которых ближе всего к x.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "arr",
    "topic_title": "Использование массивов",
    "topic_order": 3,
    "slug": "arr-25",
    "task_order": 25,
    "title": "Период дроби",
    "statement": "\tДаны натуральные числа m и n. Напечатать период десятичной дроби m/n. Например, для дроби 1/7 периодом будет (142857), а если дробь конечная, то ее период состоит из одной цифры 0.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-1",
    "task_order": 1,
    "title": "Из десятичной системы счисления в двоичную и обратно",
    "statement": "\tДесятичное целое положительное число m переводится в двоичную систему счисления, разряды этой записи переставляются в обратном порядке, и снова производится перевод в десятичную систему счисления. Напечатать в виде таблицы все полученные значения для m = 512, 513, 514,…,1023. Начало таблицы имеет следующий вид:\n\n\t\t512 1000000000 00000000011\n\n\tДля перевода числа из десятичной системы счисления в двоичную и обратно можно использовать соотношение\n\t\tm = rₙ·2ⁿ + rₙ₋₁ⁿ⁻¹ +…+ r₂·2² + r₁·2 + r₀,\n\nгде rᵢ - разряды в двоичной системе счисления, rᵢ ∈ [0,1]. Перевод чисел из одной системы счисления в другую организовать в подпрограмме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-2",
    "task_order": 2,
    "title": "Арифметические операции в различных системах вычисления",
    "statement": "\tОпределить подпрограммы сложения и умножения целых чисел, представленных в системах счисления с любым основанием от 2 до 10. Результаты выполнения проверять на десятичных числах.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-3",
    "task_order": 3,
    "title": "Двоично-десятичная система счисления",
    "statement": "\tРеализовать прямое и обратное преобразование натуральных чисел из десятичного в двоично-десятичное представление. Представить число в двоично-десятичной системе счисления означает, что надо получить последовательность двоичных цифр (нулей и единиц), при этом первые четыре двоичные цифры дают запись в виде двоичного числа первой (старшей) десятичной цифры числа, следующие четыре двоичные цифры - запись второй десятичной цифры числа и т.д. Таким образом, общее число двоичных цифр должно делиться на 4. НапримерL число 93 в двоично-десятичном представлении имеет вид 10010011, а  двоично-десятичное число 011000000111 равно 607 в десятичной системе счисления.\n\n\tВ решении использовать подпрограммы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-4",
    "task_order": 4,
    "title": "Площадь произвольного многоугольника",
    "statement": "\tДаны натуральное число n, действительные числа x₁, y₁, x₂, y₂,…,xₙ, yₙ. Найти площадь n-угольника произвольной конфигурации, вершины которого при некотором последовательном обходе имеют координаты (x₁,y₁), (x₂,y₂),…,(xₙ,yₙ). Реализовать проверку корректности исходных данных в подпрограмме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-5",
    "task_order": 5,
    "title": "Гипотеза Гольдбаха",
    "statement": "\tДано четное число n > 2. Проверить для этого числа гипотезу Гольдбаха, суть которой заключается в том, что каждое четное n, больше двух, можно представить в виде суммы двух простых чисел. Эта гипотеза на сегодняшний день не имеет строгого доказательства. Определить подпрограмму, позволяющую распознать простые числа.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-6",
    "task_order": 6,
    "title": "Упорядоченность массива",
    "statement": "\tНаписать подпрограмму, которая проверяла бы, упорядочен ли массив по неубыванию (xᵢ≤xᵢ₊₁), по невозрастанию (xᵢ≥xᵢ₊₁) или не упорядочен вообще. Привести пример использования подпрограммы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-7",
    "task_order": 7,
    "title": "Сортировка уравнения",
    "statement": "\tДана вещественная матрица X размера m×n. Упорядочить ее строки по убыванию их наибольших элементов. Использовать подпрограммы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-8",
    "task_order": 8,
    "title": "Исследование уравнения",
    "statement": "\tДаны натуральное число n и целые числа ƒ₀,…,ƒₙ. Исследовать существование целочисленных корней уравнения ƒ₀·xⁿ + ƒ₁·xⁿ⁻¹ + … + ƒₙ = 0. Если ƒₙ=0, то имеется корень, равный 0; если же ƒₙ≠0, то целочисленный корень, если он существует, принадлежит конечному множеству положительных и отрицательных делителей числа ƒₙ. Здесь следует определить подпрограмму, которая по двум заданным числам k и m (m>k≥0) позволяет определить значение наименьшего делителя числа m, превышающего k, а также подпрограмму вычисления значения многочлена по схеме Горнера:  \t\t\n\n\t\ty = (…((ƒ₀·x+ƒ₁)·x+ƒ₂)·x+…+ƒₙ₋₁)·x+ƒₙ.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-9",
    "task_order": 9,
    "title": "Многочлен с комплексными коэффициентами",
    "statement": "\tДаны натуральное число n, действительные числа x, y, a₀, b₀, a₁, b₁,…, aₙ, bₙ. Вычислить по схеме Горнера (см. задачу 8 данного раздела) значение многочлена с комплексными коэффициентами:\n\n\t\t(a₀+ib₀)(x+iy)ⁿ + (a₁+ib₁)x+iy)ⁿ⁻¹ +…+ (aₙ₋₁+ibₙ₋₁)(x+iy) + (aₙ+ibₙ).\n\n\tОпределить подпрограммы выполнения арифметических операций над комплексными числами.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-10",
    "task_order": 10,
    "title": "Числа близнецы",
    "statement": "\tДано натуральное число n. Выяснить, имеются ли среди чисел n, n+1, n+2,…, 2n близнецы (парные простые числа), т.е. простые числа, разность между которыми равна двум. Определить подпрограмму, повзоляющую распознавать простые числа.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-11",
    "task_order": 11,
    "title": "Повторяющиеся элементы",
    "statement": "\tПусть имеется большая прямоугольная матрица, некоторые столбцы которой повторяются. Разработайте такой способ представления матрицы в памяти компьютера, чтобы одинаковые столбцы запоминались не более одного раза. Определите подпрограммы сложения и умножения двух таких матриц одинакового размера. Совсем не обязательно, что одни и те же столбцы этих матриц одинаковы. Напишите программу, которая демонстрирует правильную работу подпрограмм.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-12",
    "task_order": 12,
    "title": "Треугольник в треугольнике",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂,…, x₆, y₆. Точки с координатами (x₁,y₁), (x₂,y₂), (x₃,y₃) рассматриваются как вершины первого треугольника, точки с координатами (x₄,y₄), (x₅,y₅), (x₆,y₆) - вершины второго треугольника. Выяснить, верно ли, что один треугольник целиком расположен внутри другого, и, если да, определить площадь области, принадлежащей внешнему треугольнику и не принадлежащей внутреннему (на рис.35 область заштрихована).\n\t\n\tОпределить подпрограммы, необходимые для выяснения взаимного расположения треугольников и вычисления площади треугольника.",
    "condition_image_src": "/images/4_12.png",
    "condition_image_alt": "Рисунок 35",
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-13",
    "task_order": 13,
    "title": "Диагонали четырехугольника",
    "statement": "\tВыпуклый четырехугольник задан координатами своих вершин x₁, y₁, x₂, y₂, x₃, y₃, x₄, y₄, причем вершины пронумерованы в произвольном порядке. Напишите программу вычисления координат точки пересечения диагоналей четырехугольника. Определите необходимые подпрограммы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-14",
    "task_order": 14,
    "title": "Площадь выпуклого многоугольника",
    "statement": "\tДаны натуральное число n, действительные числа x₁, y₁, x₂, y₂,…,xₙ, yₙ. Найти площадь выпуклого n-угольника, вершины которого при некотором последовательном обходе имеют координаты (x₁,y₁), (x₂,y₂),…,(xₙ,yₙ). Определите подпрограмму вычисления площади треугольника по координатам его вершин.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-15",
    "task_order": 15,
    "title": "Круг и треугольник",
    "statement": "\tДаны радиус кругу R и координаты его центра (x₀,y₀). Треугольник задан координатами вершин (x₁,y₁), (x₂,y₂), (x₃,y₃). Определить, накладываются ли фигуры друг на друга. В решении использовать подпрограммы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-16",
    "task_order": 16,
    "title": "Сумма элементов",
    "statement": "\tДана последовательность из 100 различных целых чисел. Найти сумму чисел этой последовательности, расположенных между максимальным и минимальным числами; в сумму включить и оба этих числа. Поиск максимального и минимального чисел организовать в подпрограмме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-17",
    "task_order": 17,
    "title": "Наиболее удаленные точки",
    "statement": "\tКоординаты n точек на плоскости заданы в виде двумерного массива K[n][2]. Найти номера двух точек, расстояние между которыми наибольшее. Вычисление расстояния между двумя точками организовать в подпрограмме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-18",
    "task_order": 18,
    "title": "Выпуклый многоугольник",
    "statement": "\tМногоугольник задан координатами своих вершин при их последовательном обходе. Составить подпрограмму, определяющую, является ли многоугольник выпуклым. Продемонстрировать ее работоспособность.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-19",
    "task_order": 19,
    "title": "Числа-палиндромы",
    "statement": "\tДано натуральное число N. Получить все меньшие N натуральные числа, которые являются палиндромами как в десятичной, так и в двоичной системах счисления. Натуральное число считают палиндромом, если его запись читается одинаково с начала и с конца. Определить подпрограммы конвертирования числа из десятичной системы счисления в двоичную и проверки, является ли число палиндромом.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-20",
    "task_order": 20,
    "title": "Вершины квадрата",
    "statement": "\tДаны целые числа x₁, y₁, x₂, y₂,…, xₙ, yₙ. Выяснить, найдутся ли среди точек с координатами (x₁,y₁), (x₂,y₂),…, (xₙ,yₙ) четыре таких, которые являются вершинами квадрата. Определить подпрограммы вычисления расстояния между двумя точками, определения взаимного расположения прямых и другие, необходимые для решения.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-21",
    "task_order": 21,
    "title": "Медиана множества точек",
    "statement": "\tМедианой множества точек, состоящего из четного числа точек плоскости, никакие три из которых не лежат на одной прямой, называется прямая, соединяющая две точки, с обеих сторон от которой лежит равное число точек. Для множества точек, заданных своими координатами, найти все медианы. Обеспечить проверку корректности исходных данных. В решении использовать подпрограммы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-22",
    "task_order": 22,
    "title": "Положение прямых",
    "statement": "\tПрямая на плоскости может быть задана уравнением ax + by + c = 0, где a и b одновременно не равны нулю. Пусть имеется n прямых (n≥3), заданных целыми коэффициентами a₁, b₁, c₁, a₂, b₂, c₂,…, aₙ, bₙ, cₙ. Определить, находятся ли данные прямые в общем положении, т.е. никакие две из них не совпадают и не параллельны и никакие три не пересекаются в одной точке. Решение реализовать с использованием подпрограмм определения взаимного расположения прямых.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-23",
    "task_order": 23,
    "title": "Точки в треугольнике",
    "statement": "\tПроверить справедливость предположения, что центр тяжести плоского треугольника лежит на прямой, соединяющей центр описанной окружности и точку пересечения высот треугольника, причем расстояние до точки пересечения высот в два раза больше, чем до центра описанной окружности. Определить подпрограмму вычисления координат точки пересечения прямых и другие, необходимые для решения задачи.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-24",
    "task_order": 24,
    "title": "Окружности и треугольник",
    "statement": "\tДаны вещественные числа x₁, y₁, x₂, y₂, x₃, y₃. Каждая пара чисел (xᵢ,yᵢ) (i=1,2,3) определяет координаты одной из вершин плоского треугольника. Вычислить координаты центра и радиус окружности, описанной около данного треугольника, и координаты центра и радиус окружности, вписанной в этот же треугольник. Вычисления организовать с использованием подпрограмм.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-25",
    "task_order": 25,
    "title": "Окружность Фейербаха",
    "statement": "\tПроверить справедливость утверждения, что середины сторон треугольника, основания его высот и середины отрезков, соединяющих точку пересения высот с каждой из вершин, лежат на одной окружности (окружности девяти точек, или окружности Фейербаха), центром которой является середина отрезка, соединяющего точку пересечения высот треугольника и точку пересечения перпендикуляров, проходящих через середины его сторон. Определить координаты центра и радиус окружности Фейербаха для треугольника, заданного координатами своих вершин x₁, y₁, x₂, y₂, x₃, y₃, где xᵢ,yᵢ (i=1,2,3) - действительные числа. Определить подпрограммы, необходимые для решения задачи.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-26",
    "task_order": 26,
    "title": "Быстрое возведение матрицы в степень",
    "statement": "\tДано натуральное число k и действительная квадратная матрица A порядка n. Составить программу быстрого вычисления Aᵏ. Перемножение матриц организовать в подпрограмме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-27",
    "task_order": 27,
    "title": "Точка в многоугольнике",
    "statement": "\tДаны натуральное число n (n>2) и действительные числа g, h, x₁, y₁, x₂, y₂,…,xₙ, yₙ. Точки с координатами (xᵢ,yᵢ) (i=1,…,n) являются вершинами произвольного многоугольника, заданными в порядке обхода его по периметру. Определить, лежит ли точка с координатами (g,h) внутри многоугольника. Здесь может оказаться полезной подпрограмма вычисления координат точки пересечения двух прямых.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-28",
    "task_order": 28,
    "title": "Правильный многоугольник",
    "statement": "\tДаны натуральное число n (n>2) и действительные числа x₁, y₁, x₂, y₂,…,xₙ, yₙ. Известно, что точки с координатами (xᵢ,yᵢ) (i=1,…,n) являются вершинами многоугольника, заданными в порядке обхода его по периметру. Определить, является ли многоугольник правильным. В решении использовать подпрограммы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-29",
    "task_order": 29,
    "title": "Площадь пятиугольника",
    "statement": "\tДаны действительные числа a, b, c, d. Проверить возможность ппостроения пятиугольника, изображенного на рис. 36, и найти его площадь. Проверку возможности существования треугольника и вычисления его площади по трем сторонам организовать в подпрограмме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-30",
    "task_order": 30,
    "title": "Периметр десятиугольника",
    "statement": "\tДаны действительные числа x₁, y₁, x₂, y₂,…,x₁₀, y₁₀. Найти периметр десятиугольника, вершины которого имеют соответственно координаты (x₁,y₁), (x₂,y₂),…, (x₁₀,y₁₀). Вычисление длины отрезка между двумя точками, заданными своими координатами организовать в подпрограмме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "fn",
    "topic_title": "Функции и указатели",
    "topic_order": 4,
    "slug": "fn-31",
    "task_order": 31,
    "title": "Возведение числа в целую степень",
    "statement": "\tДаны действительные числа a₁,…,a₁₀. Вычислить a₁ + a₂² +…+ a₁₀¹⁰, используя подпрограмму возведения числа в целую степень.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-1",
    "task_order": 1,
    "title": "Римские цифры",
    "statement": "\tВвести число римскими цифрами (менее 4000 в арабской записи), учитывая следующие обозначения:\n\n\t\tI-1; V-5; X-10; L-50; C-100; D-500; M-1000.\n\n\tПроверить корректность ввода исходных данных и напечатать это число арабскими цифрами.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-2",
    "task_order": 2,
    "title": "Последовательность из трех символов",
    "statement": "\tНапишите программу создания n-символьной последовательности, состоящей из совокупности 3 символов (например: \"0\", \"1\", \"2\" или \"a\", \"b\", \"c\"), в которой нет двух смежных индентичных подпоследовательностей. Для n=11 последовательность может иметь вид \"01020120210\".",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-3",
    "task_order": 3,
    "title": "Синтаксический анализатор логического выражения",
    "statement": "\tСоздать синтаксический анализатор логического выражения, состоящего из операндов, представленных числами и идентификаторами, объединенными знаками операций отношений и логическими операциями. Список идентификаторов, задействованных в выражении, вводится с клавиатуры.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-4",
    "task_order": 4,
    "title": "Исправление ошибки",
    "statement": "\tПусть имеется словарь, состоящий не менее чем из 20 слов. С клавиатуры вводятся слова, в которых может быть допущена одна из следующих ошибок:\n\t\t-искажена одна буква\n\t\t-вставлена лишняя буква\n\t\t-пропущена одна буква\n\t\t-переставлены две соседние буквы\n\tНаписать программу, обеспечивающую поиск в словаре всех слов, из которых могут получаться вводимые с клавиатуры слова.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-5",
    "task_order": 5,
    "title": "Выравнивание правого края",
    "statement": "\tМногие современные текстовые редакторы предоставляют пользователю возможность форматирования текста, тогда устанавливается фиксированная длина строки, а правый край отпечатанного текста выравнивается за счет увеличения промежутков между словами, встречающимися в строке.\n\n\tПредлагается задача выбора подходящих промежутков. За счет изменения групп пробелов внутри строки надо добиться того, чтобы строка имела заданную длину, а пробелы в конце строки отсутствовали. Количество пробелов в разных группах, располагающихся внутри строки, должно различаться не более чем на один. Напишите программу такого форматирования текста.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-6",
    "task_order": 6,
    "title": "Формула производной",
    "statement": "\tМногочлен a₀xⁿ + a₁xⁿ⁻¹ +…+ aₙ₋₁x + aₙ задан действительными коэффициентами a₀, a₁,…,aₙ. Напишите программу, которая составляла бы для данного многочлена формулу производной k-го (1≤k≤n) порядка в символьном выражении и выводила ее на экран.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-7",
    "task_order": 7,
    "title": "Шифровальная решетка",
    "statement": "\tШифровка текста с помощью решетки заключается в следующем. Решетка, т.е. квадрат из клетчатой бумаги 10×10 клеток, некоторые клетки в котором вырезаны, совмещается с целым квадратом 10×10 клеток, и через прорези на бумагу наносятся первые буквы текста. Затем решетка поворачивается на 90° и через прорези записываются следующие буквы. Это повторяется еще дважды. Таким образом, на бумагу наносится 100 букв текста. Один из вариантов такой решетки представлен на рис.38. Решетку можно представить квадратной матрицей порядка 10 из нулей и единиц (нуль изображает прорезь).\n\n\tНаписать программу, зашифровывающую и расшифровывающую текст из нескольких строк (общая длина текста не превышает 100 символов) с помощью матрицы-ключа.",
    "condition_image_src": "/images/5_7.png",
    "condition_image_alt": "Рисунок 38",
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-8",
    "task_order": 8,
    "title": "Приведение подобных",
    "statement": "\tМногочлен произвольного вида с одним неизвестным задан символьной строкой. Неизвестное в выражении представлено одной буквой, операция возведения в степень обазначена символов \"^\". Преобразовать многочлен к нормальному виду, приведя подобные члены и определив его массивом коэффициентов. Если подобных членов не окажется, вывести соответствующее сообщение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-9",
    "task_order": 9,
    "title": "Шифровка заменой со сдвигом",
    "statement": "\tЧтобы зашифровать текст, записанный с помощью русских букв и знаков препинания, его можно переписать, заменив каждую букву непосредственно следующей за ней по алфавиту (буква 'я' заменяется на 'a'). Можно производить сдвиг не на одну букву, а на n букв, где n - заданное натуральное число. Напишите программу, зашифровывающую и расшифровывающую текст, обеспечив ввод значения n с клавиатуры. ",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-10",
    "task_order": 10,
    "title": "Шифровка табличной заменой",
    "statement": "\tОдин из простейших способов шифровки текста состоит в том, что каждой букве алфавита ставится в соответствие другая буква (ее шифр), выбор которой произволен. Составьте свою шифровальную таблицу, разработайте способ ее представления, затем напишите программу, зашифровывающую и расшифровывающую текст, записанный на русском языке.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-11",
    "task_order": 11,
    "title": "Множественное число",
    "statement": "\tДля большинства существительных, оканчивающихся на -онок и -ёнок, множественно ечисло образуется с помощью суффиксов 'ат' или 'ят'. Причем если перед суффиксом стоит шипящая согласная, то используется 'ат', например: ципленок - циплята, мышонок - мышата и т.д. Имеется целый ряд исключений, из которых наиболее часто употребляются следующие: ребенок - дети, бесенок - бесенята, звонок - звонки, позвонок - позвонки, подонок - подонки, колонок - колонки, жаворонок - жаворонки, бочонок - бочонки. Другие слова-исключения можно не рассматривать.\n\n\tИз заданного текста, в котором существительные отмечены буквой \"с\" в скобках, например: Вороненок(с) выпал из гнезда(с), выбрать все существительные на -онок и -ёнок и получить их во множественном числе.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-12",
    "task_order": 12,
    "title": "Склонение существительных",
    "statement": "\tПри склонении существительных мужского рода, оканчивающихся на -ок: кружок, масленок, брелок и т.д., буква 'о' становиться беглой гласной: кружка, масленком и т.д. Из этого правила есть исключения: \n\n 1) слова из трех букв: ток, сок и т.д.\n 2) слова: скок, блок, волок, восток, иток - и слова, основа которых оканчивается на такие сочетания букв: перескок, пищеблок, юго-восток и т.д.\n 3) ряд слов-исключений, среди которых наиболее употребляемы следующие: брелок, щелок, войлок, челнок, зарок, срок, урок, знаток, поток, сток, артишок.\n\n\tИз заданного текста выбрать слова на -ок и получить их в указанном падеже; падеж указывается соответствующей буквой в скобках непосредственно после слова.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-13",
    "task_order": 13,
    "title": "Перенос слова",
    "statement": "\tПеренос русского слова с одной строки на другую с большей вероятностью выполняется правильно, если пользоваться следующими правилами:\n\n  1) две идущие подряд гласные можно разделить, если перед первой из них стоит согласная, а за второй идет хотя бы одна буква (буква 'й' при этом не рассматривается вместе с предшествующей ей гласной как единое целое)\n  2) две идущие подряд согласные можно разделить, если перед первой из них стоит гласная, а в той части слова, которая идет за второй согласной, имеется хотя бы одна гласная (буквы ь, ъ вместе с предшествующей согласной рассматриваются как единое целое)\n 3) если не удается применить первые два правила, то слово разбивается так, чтобы первая часть содержала более чем одну букву и оканчивалась на гласную, а вторая - содержала хотя бы одну согласную\n\n\tДан текст, состоящий из нескольких строк. Преобразовать текст таким образом, чтобы длина строк не превышала заданного значения, используя при этом перенос слов.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-14",
    "task_order": 14,
    "title": "В помощь радиолюбителю",
    "statement": "\tНаписать программу перевода текста на русском языке в код Морзе и обратно. Вывод результата можно сопроводить звуковыми сигналами. Код Морзе приведен в табл. 5.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-15",
    "task_order": 15,
    "title": "Постфиксная запись",
    "statement": "\tПреобразовать обычную запись арифметического выражения, состоящего из идентификаторов, знаков арифметических операций и скобок, в постфиксную (польскую) запись. В постфиксной записи скобки не используются, а знаки операций записываются после операндов, разделяемых пробелами, например:\n\n\t1) 3 + 4 ⇒ 3 4 +\n\t2) (5 - 4) * 2 ⇒ 5 4 - 2 *\n\t3) 2 * (3 + 4) * 5 ⇒ 2 3 4 + * 5 *",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-16",
    "task_order": 16,
    "title": "Синтаксический анализатор арифметического выражения",
    "statement": "\t Разработать синтаксический анализатор арифметического выражения, состоящего из операндов, представленных числами и идентификаторами, знаков арифметических операций, именами арифметических функций, предусмотренных языков программирования. Список используемых идентификаторов вводится при выполнении программы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-17",
    "task_order": 17,
    "title": "Шифровка перестановками",
    "statement": "\tЗадается натуральное число k и перестановка числе 1,…,k с помощью последовательности натуральных чисел c₁,…,cₖ, в которую входит каждое из чисел 1,…,k. При шифровке в исходном тексте последовательно выделяются группы по k символов и к каждой группе применяется зафиксированная перестановка, например: если k=5 и задана перестановка 3 2 4 5 1, то группу символов абвгд следует заменить группой вбгда. Если в последней группе меньше k символов, то к ней добавляются пробелы. Пользуясь изложенным способом, зашифровать и расшифровать заданный текст.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-18",
    "task_order": 18,
    "title": "Две строки",
    "statement": "\tДаны две строки st1 и st2. Выяснить, можно ли строку st2 получить из строки st1 вычеркиванием некоторых символов.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-19",
    "task_order": 19,
    "title": "Буквы в русском тексте",
    "statement": "\tНапишите программу, которая считывает русский текст и вычисляет частоту появления в этом тексте каждой из 33 букв русского алфавита.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-20",
    "task_order": 20,
    "title": "Заменить символы",
    "statement": "\tЗаменить в исходном тексте, состоящем из n строк, одну последовательность символов на другую. Замена должна выполняться, начиная с заданной позиции (номер строки и номер символа в строке); каждая замена должна сопровождаться запросом на ее осуществление. Все необходимые данные определить в диалоговом режиме.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-21",
    "task_order": 21,
    "title": "Палиндромы",
    "statement": "\tПалиндром - это сочетание символов, которое читается одинаково слева направо и справа налево. Палиндром может быть отдельное слово (ШАЛАШ, ТОПОТ, ПОП), число (4884, 121) или фраза (STRAP ON - NO PARTS, А РОЗА УПАЛА НА ЛАПУ АЗОРА).\n\t\n\tНайдите в заданном тексте, состоящем из n строк, все слова и числа-палиндромы; в словах допускается перенос с одной строки на другую.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-22",
    "task_order": 22,
    "title": "Стиль автора",
    "statement": "\tИзвестно, что одной из характеристик стиля автора является длина предложений. Дан текст, состоящий из нескольких предложений, записанных на n строках. Определить среднее количество слов в предложении. Первое слово предложения записывается с прописной буквы, а заканчивается предложение одним из следующих знаков препинания: \".\", \"!\", \"?\", \"…\", - за которым стоит пробел.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-23",
    "task_order": 23,
    "title": "Склонение числительных",
    "statement": "\tВ русском языке склонение числительных часто вызывает затруднения. Напишите программу, которая считывает натуральное число n, а затем печатает количественное числительное, обозначающее n, в падеже, указанном пользователем. ",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-24",
    "task_order": 24,
    "title": "Две строки",
    "statement": "\tДаны две строки st1 и st2. Выяснить, можно ли из строки st1 получить строку st2 путем перестановки символов.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-25",
    "task_order": 25,
    "title": "Повторы слов",
    "statement": "\tДан текст, содержащий n строк. Для каждого из слов указать, сколько раз оно встречается в тексте.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-26",
    "task_order": 26,
    "title": "Количество гласных",
    "statement": "\tДан текст, состоящий из нескольких предложений, записанных на n строках. Найти в этом тексте все слова, содержащие наибольшее количество гласных букв: а, е, ё, и, о, у, ы, э, ю, я - в русском; a, e, i, o, u - в латинском алфавитах.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "str",
    "topic_title": "Обработка символьных строк",
    "topic_order": 5,
    "slug": "str-27",
    "task_order": 27,
    "title": "Шифр Гронсфельда",
    "statement": "\tКлючом шифра Гронсфельда является пятизначное число. Буквы текста разбиваются на группы по пять букв, цифры и другие символы не шифруются. Каждая буква в группе заменяется буквой, отстоящей в алфавите от исходной на количество букв, определяемое соответсвующей цифрой ключа. Так, для первой буквы используется сдвиг на количество букв, равное первой цифре, для второй - равное второй цифре и т.д.\n\n\tНапишите программу, которая зашифровывает и расшифровывает текст, записанный на нескольких строках, с использованием шифра Гронсфельда. Текст и ключ шифра задается пользователем.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-1",
    "task_order": 1,
    "title": "Зашифровать текст",
    "statement": "\tДан текстовый файл, содержащий текст, который должен быть зашифрован по следующему принципу: текст записывается в квадратную матрицу (матрица заполняется по строкам), а затем прочитывается по спирали, начиная с центра (рис.40).\n\n\tНаписать программу, считывающую текст из файла, заполняющую матрицу для шифрования текста, зашифровающую текст и сохраняющую его в символьном файле. \n\n\tРазмер матрицы определить, исходя из количества символов в тексте (текст содержит не более 10000 знаков), и сохранять в символьном виде в первых трех символах файла.",
    "condition_image_src": "/images/6_1.png",
    "condition_image_alt": "Рисунок 40",
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-2",
    "task_order": 2,
    "title": "Расшифровать текст",
    "statement": "\tДан символьный файл, содержащий текст, зашифрованный по следующему принципу: текст\nбыл записан в квадратную матрицу, а затем прочитан по спирали, начиная с центра (см. рис.40). \n\n\tРазмер матрицы хранится в символьном виде в первых трех символах файла. Написать программу, расшифровывающую текст из файла. Расшифрованный текст вывести на экран.",
    "condition_image_src": "/images/6_1.png",
    "condition_image_alt": "Рисунок 40",
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-3",
    "task_order": 3,
    "title": "Слова-палиндромы",
    "statement": "\tДан текстовый файл. Найти в тексте слова-палиндромы, то есть слова, которые одинаково читаются слева направо и справа налево. Если таких слов в тексте нет, вывести соответсвующее сообщение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-4",
    "task_order": 4,
    "title": "Арифметическая прогрессия",
    "statement": "\tДан бинарный файл, содержащий целые числа a₁, b₁, a₂, b₂,…, каждая пара чисел a и b определяет числитель и знаменатель натуральной дроби а/b. Проверить, образуют ли дроби арифметическую прогрессию. По результатам проверки вывести на экран соответствующее сообщение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-5",
    "task_order": 5,
    "title": "Два знака подряд",
    "statement": "\tДан текстовый файл. Проверить, не встречаются ли в данном тексте два знака арифметических операций, идущих подряд. например: +-3.5; /-12.4 и т.п. Если такие ситуации будут обнаружены, то выдать на экран сообщение об ошибке с указанием номера строки и номера позиции.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-6",
    "task_order": 6,
    "title": "Найти слово",
    "statement": "\tДан текстовый файл. Определить, сколько раз встречается в нем заданное пользователем слово. Вывести на экран номера строк, где это слово найдено (программа должна находить слово независимо от регистра, на котором это слово набрано).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-7",
    "task_order": 7,
    "title": "Библиографический поиск",
    "statement": "\tУ вас есть файл со списком названий книг и статей. Ваша программа должна читать ключевые слова и определять, находятся ли соответствующие им названия книг и статей в списке. Названия, содержащие ключевые слова, печатаются.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-8",
    "task_order": 8,
    "title": "Роза ветров",
    "statement": "\tСоздать файл, содержащий информацию о направлении ветра на каждый день некоторого года. Информация включает дату (число, месяц) и направление ветра (северный, северо-восточный, восточный, юго-восточный, южный, юго-западный, западный или северо-западный). Составить программу построения розы ветров на весь год и на каждое время года в отдельности. Программа должна определять долю дней в соответствующем периоде на каждое направление ветра.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-9",
    "task_order": 9,
    "title": "Ломаная линия",
    "statement": "\tДан файл действительных чисел. Первые два числа задают координаты начала ломаной линии, каждая следующая пара чисел соответствует длине очередного отрезка ломаной и углу его наклона к оси x. Определить, образует ли ломаная замкнутый многоугольник, и в случае положительного ответа указать, сколько углов он имеет.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-10",
    "task_order": 10,
    "title": "Квадраты",
    "statement": "\tДан файл действительных чисел, каждая тройка чисел определяет на плоскости квадрат со сторонами, параллельными координатным осям, причем первые два числа определяют координаты центра квадрата, а третье число - длину его стороны. Определить, имеются ли на плоскости точки, принадлежащие всем квадратам.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-11",
    "task_order": 11,
    "title": "Числа Фибоначчи",
    "statement": "\tДан файл, компоненты которого являются предположительно последовательными числами Фибоначии u₀, u₁,…,uₙ. Проверить справедливость предположения и при положительном результате дополнить файл последовательными числами Фибоначчи uₙ₊₁,…, uₙ₊ₖ, где k - заданное натуральное число.\n\n\tЧисла Фибоначчи формируются по следующему закону: u₀=0, u₁=1, uᵢ=uᵢ₋₁ + uᵢ₋₂ (i=2,3…).\n\n\n//₀ ₁ ₂ ₃ ₄ ₅ ₆ ₇ ₈ ₉\n//ₐ ₑ ₕ ᵢ ⱼ ₖ ₗ ₘ ₙ ₒ ₚ ᵣ ₛ ₜ ᵤ ᵥ ₓ\n//₋₊",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-12",
    "task_order": 12,
    "title": "Прописные буквы",
    "statement": "\tДан текстовый файл. Получить новый файл, образованный из первого заменой всех его строчных (маленьких) букв прописными (большими). Если замена не производилась, сообщить об этом.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-13",
    "task_order": 13,
    "title": "Многочлен с рациональными коэффициентами",
    "statement": "\tВычислить по схеме Горнера значение многочлена с коэффициентами, представленными рациональными дробями, для переменной, также являющейся рациональной дробью. Числители и знаменатели коэффициентов записаны в файле: вначале числитель и знаменатель старшего коэффициента (при неизвестном в старшей степени), затем числитель и знаменатель коэффициента при неизвестном в степени на единицу меньше старшей и т.д., в последнюю очередь числитель и знаменатель свободного члена. Значение переменной определяется пользователем.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-14",
    "task_order": 14,
    "title": "Форматирование текста",
    "statement": "\tДан текстовый файл, который содержит строки различной длины. Создайте новый файл, в котором сохраните исходный текст в отформатированном виде, т.е. в тексте не должно быть строк длиной, превышающей заданную, правый край текста должен быть выровнен за счет равномерного увеличения промежутков между словами. Разбивать строки разрешается только по концам слов.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-15",
    "task_order": 15,
    "title": "Сравнить файлы",
    "statement": "\tДаны два текстовых файла. Определить, совпадают ли компоненты первого файла с компонентами второго файла. Если нет, то получить номер строки и позицию символа в этой строке, начиная с которого файлы отличаются между собой. В случае, когда один из файлов повторяет начало другого (более длинного) файла, ответом должно быть соответствующее сообщение с указанием имени длинного файла и номера первой строки, которая не входит в короткий файл.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-16",
    "task_order": 16,
    "title": "Составить словарь",
    "statement": "\tДан текстовый файл. Составить словарь из 20 наиболее часто встречающихся в этом тексте слов. Слова расположить в файле в алфавитном порядке.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-17",
    "task_order": 17,
    "title": "Разбить текст на страницы",
    "statement": "\tДан текстовый файл. Преобразовать его, разбив текст на страницы и пронумеровав их, причем номер нечетной страницы должен размещаться в правом нижнем углу, а номер четной страницы - в ее левом нижнем углу. Число строк на странице задается, а ширина страницы определяется самой длинной строкой на данной странице. Конец страницы отмечается символом с кодом 12, который помещается в отдельной строке.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-18",
    "task_order": 18,
    "title": "Календарь на год",
    "statement": "\tНаписать программу формирования календаря для любого года, начиная с 1900 года (1 января 1900 года - понедельник). Результатом работы программы должен быть текстовый файл, содержащий календарь в привычном для пользователя виде, что позволит просматривать его и получать копии, не прибегая к новым прогонам программы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-19",
    "task_order": 19,
    "title": "Удалить повторения",
    "statement": "\tДан файл, компоненты которого являются целыми числами. Получить новый файл, образованный из первого исключением повторных вхождений одного и того же числа. Новый файл должен иметь имя исходного файла, у первого файла необходимо изменить расширение.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-20",
    "task_order": 20,
    "title": "Монотонные последовательности",
    "statement": "\tДан файл, компонентами которого являются действительные числа. Определить размер самой длинной монотонной последовательности, значения этой последовательности распечатать на экране.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-21",
    "task_order": 21,
    "title": "Два файла - в один",
    "statement": "\tПусть имеются два файла с компонентами, являющимися действительными или целыми числами, упорядоченными по невозрастанию. Требуется собрать компоненты этих файлов в упорядоченном виде в третьем файле. Количество сравнений не должно превосходить р+q, где р и q - число компонентов в исходных файлах.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-22",
    "task_order": 22,
    "title": "Сортировка файла",
    "statement": "\tДан файл, компонентами которого являются целые или действительные числа. Преобразовать файл, упорядочив его компоненты каким-либо образом. При решении можно использовать вспомогательные файлы.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-23",
    "task_order": 23,
    "title": "Заменить числа числительными",
    "statement": "\tИмеется текстовый файл, в котором хранится некоторый текст. В тексте встречаются числа, записанные в цифровом представлении, а после числа в скобках одной буквой указан падеж, в котором это число следует читать. Напишите программу, которая на основе имеющегося файла создает новый файл, заменяя числа количественными числительными в указанном падеже.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-24",
    "task_order": 24,
    "title": "Вставить блок",
    "statement": "\tДаны два текстовых файла, имена которых указывает пользователь. В первый файл перед строкой с номером N₁ вставить текст из второго файла, содержащий строки с N₁ по N₂ (N₁<N₂).",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-25",
    "task_order": 25,
    "title": "Перенести блок",
    "statement": "\tДан текстовый файл, имя которого указывает пользователь. Перенести в нем строки с N₁ по N₂, поместив их перед N₃ строкой, причем N₁ меньше N₂, N₃ может быть как меньше N₁, так и больше N₂. На старом месте строки должны быть удалены.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-26",
    "task_order": 26,
    "title": "Слово в файле",
    "statement": "\tДан текстовый файл. Найти в этом файле наиболее часто повторяющееся слово и вывести его на экран.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  },
  {
    "topic_slug": "file",
    "topic_title": "Работа с файлами",
    "topic_order": 6,
    "slug": "file-27",
    "task_order": 27,
    "title": "Треугольная матрица",
    "statement": "\tДан файл действительных чисел; первое число определяет размер квадратной матрицы (дробная часть его равна нулю), остальные числа являются элементами этой матрицы. Проверить, является ли матрица треугольной наддиагональной, т.е. такой, у которой элементы, расположенные ниже главной диагонали, равны нулю.",
    "condition_image_src": null,
    "condition_image_alt": null,
    "examples": [],
    "cases": []
  }
]
$catalog$::jsonb)
    loop
        insert into topics (slug, title, sort_order)
        values (entry->>'topic_slug', entry->>'topic_title', (entry->>'topic_order')::integer)
        on conflict (slug) do nothing;

        insert into tasks (topic_id, slug, sort_order)
        select id, entry->>'slug', (entry->>'task_order')::integer
        from topics where slug = entry->>'topic_slug'
        on conflict (slug) do nothing;

        select id, published_version_id into strict imported_task_id, current_version_id
        from tasks
        where slug = entry->>'slug'
        for update;

        select coalesce(max(version), 0) + 1 into next_version
        from task_versions where task_id = imported_task_id;

        -- Supersede legacy pilots and the original, unedited four-case loop-1 version.
        if next_version > 1 and not (
            next_version = 2
            and entry->>'slug' in ('cond-1', 'cond-2', 'cond-3', 'cond-4', 'cond-5', 'loop-1', 'arr-1')
            and exists (
                select 1 from task_versions
                where id = current_version_id and checker_kind = 'alic_iotest_v1'
                    and title = entry->>'title' and statement <> entry->>'statement'
            )
            or entry->>'slug' = 'loop-1'
            and exists (
                select 1 from task_versions
                where id = current_version_id and title = entry->>'title' and statement = entry->>'statement'
                    and checker_kind = 'alic_iotest_v1' and submission_kind = 'program'
                    and condition_image_src is null and condition_image_alt is null
                    and time_limit_ms = 1000 and memory_limit_bytes = 64 * 1024 * 1024
                    and output_limit_bytes = 64 * 1024
            )
            and not exists (select 1 from task_examples where task_version_id = current_version_id)
            and (select count(*) from test_cases where task_version_id = current_version_id) = 4
            and not exists (
                select 1 from jsonb_to_recordset((entry->'cases') - 4)
                    as stock(position integer, input text, comparison_kind text, expected_outputs text[])
                where not exists (
                    select 1 from test_cases c
                    where c.task_version_id = current_version_id and c.position = stock.position
                        and c.comparison_kind = stock.comparison_kind and c.input = convert_to(stock.input, 'UTF8')
                        and c.expected_outputs = array(select convert_to(output, 'UTF8') from unnest(stock.expected_outputs) as v(output))
                )
            )
        ) then
            continue;
        end if;

        insert into task_versions (
            task_id, version, title, statement, condition_image_src, condition_image_alt,
            submission_kind, checker_kind, time_limit_ms, memory_limit_bytes, output_limit_bytes, published_at
        )
        values (
            imported_task_id, next_version, entry->>'title', entry->>'statement',
            entry->>'condition_image_src', entry->>'condition_image_alt', 'program',
            'alic_iotest_v1', 1000, 64 * 1024 * 1024, 64 * 1024, now()
        )
        returning id into imported_version_id;

        insert into task_examples (task_version_id, position, input, expected_output)
        select imported_version_id, example.position, example.input, example.expected_output
        from jsonb_to_recordset(entry->'examples')
            as example(position integer, input text, expected_output text);

        insert into test_cases (task_version_id, position, input, expected_outputs, comparison_kind)
        select imported_version_id, c.position, convert_to(c.input, 'UTF8'),
               array(
                   select convert_to(output, 'UTF8')
                   from unnest(c.expected_outputs) with ordinality as variants(output, position)
                   order by position
               ), c.comparison_kind
        from jsonb_to_recordset(entry->'cases')
             as c(position integer, input text, comparison_kind text, expected_outputs text[]);

        update tasks set published_version_id = imported_version_id where id = imported_task_id;
    end loop;
end;
$import$;

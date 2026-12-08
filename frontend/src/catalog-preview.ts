import type { Task, TopicGroup } from './api'

export const previewCatalog: TopicGroup[] = [
  {
    "slug": "cond",
    "title": "Программирование условий",
    "description": "",
    "tasks": [
      {
        "slug": "cond-1",
        "title": "Старояпонский календарь",
        "judge_available": true
      },
      {
        "slug": "cond-2",
        "title": "Пересечение прямых",
        "judge_available": true
      },
      {
        "slug": "cond-3",
        "title": "Биквадратное уравнение",
        "judge_available": true
      }
    ]
  },
  {
    "slug": "loop",
    "title": "Циклические задачи",
    "description": "",
    "tasks": [
      {
        "slug": "loop-1",
        "title": "Автоморфные числа",
        "judge_available": true
      },
      {
        "slug": "loop-2",
        "title": "Простые числа",
        "judge_available": true
      },
      {
        "slug": "loop-3",
        "title": "Простые сомножители",
        "judge_available": true
      },
      {
        "slug": "loop-4",
        "title": "Сумма квадратов",
        "judge_available": true
      },
      {
        "slug": "loop-5",
        "title": "Парные простые числа",
        "judge_available": true
      }
    ]
  },
  {
    "slug": "arr",
    "title": "Использование массивов",
    "description": "",
    "tasks": [
      {
        "slug": "arr-1",
        "title": "Улитка",
        "judge_available": true
      },
      {
        "slug": "arr-2",
        "title": "Слияние двух массивов",
        "judge_available": true
      }
    ]
  },
  {
    "slug": "fn",
    "title": "Функции и указатели",
    "description": "",
    "tasks": [
      {
        "slug": "fn-1",
        "title": "Из десятичной системы счисления в двоичную и обратно",
        "judge_available": false
      }
    ]
  },
  {
    "slug": "str",
    "title": "Обработка символьных строк",
    "description": "",
    "tasks": [
      {
        "slug": "str-1",
        "title": "Римские цифры",
        "judge_available": false
      }
    ]
  }
]

export const previewTasks: Record<string, Task> = {
  "cond-1": {
    "slug": "cond-1",
    "title": "Старояпонский календарь",
    "judge_available": true,
    "statement": "В старояпонском календаре был принят 60-летний цикл, состоявший из пяти 12-летних подциклов. Подциклы обозначались названиями цвета: зеленый, красный, желтый, белый и черный. Внутри каждого подцикла годы носили названия животных: крысы, коровы, тигра, зайца, дракона, змеи, лошади, овцы, обезьяны, курицы, собаки и свиньи. 1984 год - год зеленой крысы - был началом очередного цикла.\n\nНаписать программу, которая вводит номер некоторого года нашей эры и печатает его название по старояпонскому календарю.\n\nВывод названий должен быть в родительном падеже.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": [
      {
        "input": "1984",
        "expected_output": "Год зеленой крысы"
      }
    ]
  },
  "cond-2": {
    "slug": "cond-2",
    "title": "Пересечение прямых",
    "judge_available": true,
    "statement": "Даны числа a₁, b₁, c₁, a₂, b₂, c₂. Напечатать координаты точки пересечения прямых, описываемых уравнениями\n\n\t\ta₁x + b₁y = c₁\n\t\ta₂x + b₂y = c₂\n\nлибо сообщить, что эти прямые совпадают, не пересекаются или вовсе не существуют.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "cond-3": {
    "slug": "cond-3",
    "title": "Биквадратное уравнение",
    "judge_available": true,
    "statement": "Даны числа a, b и c (a≠0). Полностью исследовать биквадратное уравнение\n\n\t\tax⁴ + bx² + c = 0\n\nт.е. найти два или четыре вещественных корня, если корней нет, то сообщить об этом.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "loop-1": {
    "slug": "loop-1",
    "title": "Автоморфные числа",
    "judge_available": true,
    "statement": "Автоморфными называются числа, которые содержатся в последних разрядах их квадрата, например\n\n\t\t5 = 25\n\t\t25 = 625\n\nНапишите программу для нахождения заданного количества автоморфных чисел.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "loop-2": {
    "slug": "loop-2",
    "title": "Простые числа",
    "judge_available": true,
    "statement": "Выпишите все простые числа, в интервале между 'a' и 'b'. Простым числом называется число, которое делится только на единицу и на само себя.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "loop-3": {
    "slug": "loop-3",
    "title": "Простые сомножители",
    "judge_available": true,
    "statement": "Любое число может быть единственным образом разложено на простые множители. Напишите программу для выполнения такого разложения.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "loop-4": {
    "slug": "loop-4",
    "title": "Сумма квадратов",
    "judge_available": true,
    "statement": "Можно ли заданное натуральное число M представить в виде суммы двух квадратов натуральных чисел? Напишите программу решения этой задачи.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "loop-5": {
    "slug": "loop-5",
    "title": "Парные простые числа",
    "judge_available": true,
    "statement": "Парными простыми числами называют два простых числа, разность которых равна двум, например: 3 и 5, 17 и 19.\nНапишите программу решения этой задачи.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "arr-1": {
    "slug": "arr-1",
    "title": "Улитка",
    "judge_available": true,
    "statement": "Ввести число n и заполнить двумерный массив размера n×n числами 1, 2, 3, ... по спирали (см. рис. 22).",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "arr-2": {
    "slug": "arr-2",
    "title": "Слияние двух массивов",
    "judge_available": true,
    "statement": "Даны два числа m и n и два упорядоченных по неубыванию массива A[1]≤A[2]≤...≤A[m] и B[1]≤B[2]≤...≤B[n]. Образовать из элементов этих массивов новый массив C, также упорядоченный по неубыванию: C[1]≤C[2]≤...≤C[m+n].",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "fn-1": {
    "slug": "fn-1",
    "title": "Из десятичной системы счисления в двоичную и обратно",
    "judge_available": false,
    "statement": "Десятичное целое положительное число m переводится в двоичную систему счисления, разряды этой записи переставляются в обратном порядке, и снова производится перевод в десятичную систему счисления. Напечатать в виде таблицы все полученные значения для m = 512, 513, 514,…,1023. Начало таблицы имеет следующий вид:\n\n\t\t512 1000000000 00000000011\n\n\tДля перевода числа из десятичной системы счисления в двоичную и обратно можно использовать соотношение\n\t\tm = rₙ·2ⁿ + rₙ₋₁ⁿ⁻¹ +…+ r₂·2² + r₁·2 + r₀,\n\nгде rᵢ - разряды в двоичной системе счисления, rᵢ ∈ [0,1]. Перевод чисел из одной системы счисления в другую организовать в подпрограмме.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  },
  "str-1": {
    "slug": "str-1",
    "title": "Римские цифры",
    "judge_available": false,
    "statement": "Ввести число римскими цифрами (менее 4000 в арабской записи), учитывая следующие обозначения:\n\n\t\tI-1; V-5; X-10; L-50; C-100; D-500; M-1000.\n\n\tПроверить корректность ввода исходных данных и напечатать это число арабскими цифрами.",
    "version": 1,
    "submission_kind": "program",
    "function_signature": null,
    "time_limit_ms": 1000,
    "memory_limit_bytes": 67108864,
    "output_limit_bytes": 65536,
    "examples": []
  }
}

#include <algorithm>
#include <array>
#include <charconv>
#include <cmath>
#include <cstdlib>
#include <limits>
#include <iostream>
#include <optional>
#include <string>
#include <string_view>
#include <system_error>
#include <vector>

namespace {

bool read_size(std::streamsize& size) {
  std::string header;
  if (!std::getline(std::cin, header) || std::cin.eof()) {
    return false;
  }

  const char* end = header.data() + header.size();
  const auto [next, error] = std::from_chars(header.data(), end, size);
  return error == std::errc{} && next == end && size >= 0;
}

bool read_block(std::string& data) {
  std::streamsize length = 0;
  if (!read_size(length) || static_cast<std::size_t>(length) > data.max_size()) {
    return false;
  }

  data.resize(static_cast<std::size_t>(length));
  return static_cast<bool>(std::cin.read(data.data(), length));
}

void fold_case(std::string& text) {
  for (std::size_t i = 0; i < text.size(); ++i) {
    const auto first = static_cast<unsigned char>(text[i]);
    if (first >= 'A' && first <= 'Z') {
      text[i] = static_cast<char>(first + ('a' - 'A'));
    } else if (first == 0xD0 && i + 1 < text.size()) {
      const auto second = static_cast<unsigned char>(text[i + 1]);

      // UTF-8 encodings of Ё and А through Я.
      if (second == 0x81) {
        text[i] = '\xD1';
        text[++i] = '\x91';
      } else if (second >= 0x90 && second <= 0xAF) {
        const bool low_half = second < 0xA0;
        text[i] = low_half ? '\xD0' : '\xD1';
        text[++i] = static_cast<char>(low_half ? second + 0x20 : second - 0x20);
      }
    }
  }
}

enum class Rule {
  exact, equals_folded, contains_folded, numeric_sequence, numeric_multiset,
  nonconsecutive_digits, four_squares, rotating_lattice
};

std::optional<Rule> parse_rule(std::string_view name) {
  if (name == "exact") {
    return Rule::exact;
  }
  if (name == "text_equals_folded") {
    return Rule::equals_folded;
  }
  if (name == "text_contains_folded") {
    return Rule::contains_folded;
  }
  if (name == "numeric_sequence") {
    return Rule::numeric_sequence;
  }
  if (name == "numeric_multiset") {
    return Rule::numeric_multiset;
  }
  if (name == "alic_nonconsecutive_digits") {
    return Rule::nonconsecutive_digits;
  }
  if (name == "alic_four_squares") {
    return Rule::four_squares;
  }
  if (name == "alic_rotating_lattice") {
    return Rule::rotating_lattice;
  }
  return std::nullopt;
}

bool read_actual(Rule rule, std::string& actual) {
  if (!read_block(actual)) {
    return false;
  }
  if (rule == Rule::equals_folded || rule == Rule::contains_folded) {
    const auto last = actual.find_last_not_of(" \t\r\n");
    actual.resize(last == std::string::npos ? 0 : last + 1);
    fold_case(actual);
  }
  return true;
}

// Alic recognizes numbers embedded in labels, punctuation and tables.
std::optional<std::vector<double>> numbers(const std::string& text) {
  std::vector<double> result;
  for (const char* pos = text.c_str(); pos < text.c_str() + text.size();) {
    if ((*pos < '0' || *pos > '9') && *pos != '.' && *pos != '-' && *pos != '+') {
      ++pos;
      continue;
    }
    char* next = nullptr;
    const auto value = std::strtod(pos, &next);
    if (next == pos) {
      ++pos;
      continue;
    }
    if (!std::isfinite(value)) {
      return std::nullopt;
    }
    result.push_back(value);
    pos = next;
  }
  return result;
}

bool valid_nonconsecutive_digits(const std::string& actual) {
  std::array<int, 5> digits{};
  std::array<bool, 9> seen{};
  std::size_t size = 0;
  for (const char ch : actual) {
    if (ch < '0' || ch > '9') {
      continue;
    }
    const int digit = ch - '0';
    if (size == digits.size() || digit < 1 || digit > 8 || seen[digit]) {
      return false;
    }
    seen[digit] = true;
    digits[size++] = digit;
  }
  constexpr std::array pairs{
      std::pair{0, 1}, std::pair{0, 2}, std::pair{1, 2}, std::pair{2, 3}, std::pair{2, 4}};
  return size == digits.size() && std::ranges::none_of(pairs, [&](const auto& pair) {
    return std::abs(digits[pair.first] - digits[pair.second]) == 1;
  });
}

bool valid_four_squares(const std::vector<double>& actual, const std::string& expected) {
  const auto target = numbers(expected);
  if (!target || target->size() != 1 || actual.size() != 4) {
    return false;
  }
  int sum = 0;
  for (const auto value : actual) {
    const auto next = sum + value * value;
    if (next > std::numeric_limits<int>::max()) {
      return false;
    }
    // Alic accumulates into an int, truncating after every addition.
    sum = static_cast<int>(next);
  }
  return sum == target->front();
}

bool valid_rotating_lattice(const std::vector<double>& actual) {
  constexpr std::size_t side = 10;
  std::array<bool, side * side> holes;
  holes.fill(true);
  for (std::size_t i = 0; i < std::min(holes.size(), actual.size()); ++i) {
    holes[i] = std::abs(actual[i]) < 1;
  }
  const auto hole = [&](std::size_t row, std::size_t column) {
    return holes[row * side + column];
  };
  const auto last = side - 1;
  for (std::size_t row = 0; row < side / 2; ++row) {
    for (std::size_t column = 0; column < side / 2; ++column) {
      if (hole(row, column) + hole(column, last - row) +
          hole(last - row, last - column) + hole(last - column, row) != 1) {
        return false;
      }
    }
  }
  return true;
}

bool matches(Rule rule, const std::string& actual, std::string& expected) {
  switch (rule) {
    case Rule::exact:
      return actual == expected;
    case Rule::equals_folded:
      fold_case(expected);
      return actual == expected;
    case Rule::contains_folded:
      fold_case(expected);
      return actual.find(expected) != std::string::npos;
    case Rule::nonconsecutive_digits:
      return valid_nonconsecutive_digits(actual);
    default:
      break;
  }
  auto values = numbers(actual);
  if (!values) {
    return false;
  }
  if (rule == Rule::four_squares) {
    return valid_four_squares(*values, expected);
  }
  if (rule == Rule::rotating_lattice) {
    return valid_rotating_lattice(*values);
  }
  auto target = numbers(expected);
  if (!target) {
    return false;
  }
  if (rule == Rule::numeric_multiset) {
    std::ranges::sort(*values);
    std::ranges::sort(*target);
  }
  return *values == *target;
}

bool read_expected(Rule rule, const std::string& actual, std::string& expected,
                   bool& matched) {
  if (!read_block(expected)) {
    return false;
  }
  if (!matched) {
    matched = matches(rule, actual, expected);
  }
  return true;
}

int check_single(Rule rule) {
  std::string actual;
  std::string expected;
  bool matched = false;
  if (!read_actual(rule, actual) || !read_expected(rule, actual, expected, matched)) {
    return 2;
  }
  while (std::cin.peek() != std::char_traits<char>::eof()) {
    if (!read_expected(rule, actual, expected, matched)) {
      return 2;
    }
  }
  if (std::cin.bad()) {
    return 2;
  }
  return matched ? 0 : 1;
}

int check_stream() {
  std::string rule_name;
  std::string actual;
  std::string expected;
  while (std::cin.peek() != std::char_traits<char>::eof()) {
    std::streamsize expected_count = 0;
    if (!read_block(rule_name) || !read_size(expected_count) || expected_count == 0) {
      return 2;
    }
    const auto rule = parse_rule(rule_name);
    if (!rule || !read_actual(*rule, actual)) {
      return 2;
    }

    bool matched = false;
    for (std::streamsize i = 0; i < expected_count; ++i) {
      if (!read_expected(*rule, actual, expected, matched)) {
        return 2;
      }
    }
    if (!std::cout.put(matched ? '0' : '1').flush()) {
      return 2;
    }
  }
  return std::cin.bad() ? 2 : 0;
}

}  // namespace

int main(int argc, char** argv) {
  std::ios::sync_with_stdio(false);
  std::cin.tie(nullptr);
  if (argc != 2) {
    return 2;
  }
  if (std::string_view(argv[1]) == "--stream") {
    return check_stream();
  }
  const auto rule = parse_rule(argv[1]);
  return rule ? check_single(*rule) : 2;
}

FILE_NAME = "input/input.txt"
PATTERN = "roygbv"


def get_file(file_name: str) -> str:
    with open(file_name, "r") as file:
        return file.read().strip()


def rearrange_program(program: str, pattern: str) -> str:
    remaining = list(program)
    current = pattern[0]
    rearranged = []

    while remaining:
        best_color = remaining[0]
        best_dist = get_distance(pattern, current, best_color)

        for color in remaining[1:]:
            dist = get_distance(pattern, current, color)
            if dist > best_dist:
                best_dist = dist
                best_color = color

        remaining.remove(best_color)
        rearranged.append(best_color)
        current = best_color

    return "".join(rearranged)


def get_distance(pattern: str,
                 current_color: str,
                 next_color: str) -> int:
    len_pattern = len(pattern)
    i = pattern.index(current_color)
    j = pattern.index(next_color)
    distance = (j - i) % len_pattern
    return len_pattern if distance == 0 else distance


def main() -> None:
    program = get_file(FILE_NAME)
    program = rearrange_program(program, PATTERN)
    distance = 0
    current_color = PATTERN[0]
    for target_color in program:
        distance += get_distance(PATTERN, current_color, target_color)
        current_color = target_color
    print(distance)


if __name__ == "__main__":
    main()

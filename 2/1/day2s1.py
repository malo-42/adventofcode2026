FILE_NAME = "input/input.txt"
PATTERN = "roygbv"


def get_file(file_name: str) -> str:
    """Returns the content as str"""
    with open(file_name, "r") as file:
        return file.read().strip()


def get_distance(pattern: str,
                 current_color: str,
                 next_color: str) -> int:
    """Returns the distance between two waypoints"""
    len_pattern = len(pattern)
    i = pattern.index(current_color)
    j = pattern.index(next_color)
    distance = (j - i) % len_pattern
    return len_pattern if distance == 0 else distance


def main() -> None:
    program = get_file(FILE_NAME)
    distance = 0
    current_color = PATTERN[0]
    for target_color in program:
        distance += get_distance(PATTERN, current_color, target_color)
        current_color = target_color
    print(distance)


if __name__ == "__main__":
    main()

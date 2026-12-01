FILE_NAME = "input/input.txt"
N = 3


def init_dict(file_name: str) -> dict[str, int]:
    dict_: dict[str, int] = {}
    with open(file_name) as file:
        for line in file:
            line = line.strip()
            dict_[line] = dict_.get(line, 0) + 1
    return dict_


def get_ntop(dict_: dict[str, int], n: int) -> list[int]:
    top = sorted(dict_.items(), key=lambda item: item[1], reverse=True)[:n]
    return [int(key) for key, _ in top]


def multiply(list_: list[int]) -> int:
    if not list_:
        return 0
    res = 1
    for num in list_:
        res *= num
    return res


def main() -> None:
    dict_: dict[str, int] = init_dict(FILE_NAME)
    list_: list[int] = get_ntop(dict_, N)
    res = multiply(list_)
    print(res)


if __name__ == "__main__":
    main()

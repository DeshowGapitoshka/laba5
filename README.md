# laba5

## Run

solution --method naive вход.txt выход.txt   - запуск с алгоритмом наивного поиска
solution --method ac    вход.txt выход.txt   – запуск с алгоритмом Ахо-Корасика
solution --bench число naive/ac вход.txt     - запуск сравнения алгоритмов наивного поиска и Ахо-Корасика.
solution --bench число naive/KMP вход.txt    - запуск сравнения алгоритмов наивного поиска и Кнута-Морриса-Пратта.

## Building

go build -o solution          Linux 
go build -o solution.exe      Windows
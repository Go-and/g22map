package main

import "fmt"

func main() {
    // 1. Объявление и инициализация
    // Пустая map: ключи string, значения int
    var m1 map[string]int
    fmt.Println("m1:", m1) // m1: map[] (nil-map)

    // 2. Инициализация с помощью make
    m2 := make(map[string]int)
    m2["age"] = 25
    fmt.Println("m2:", m2) // m2: map[age:25]

    // 3. Литеральная инициализация
    m3 := map[string]int{
        "apple":  5,
        "banana": 2,
    }
    fmt.Println("m3:", m3) // m3: map[apple:5 banana:2]

    // 4. Основные операции
    // Добавление/обновление элемента
    m3["orange"] = 3
    fmt.Println("После добавления:", m3)

    // Получение значения
    apples := m3["apple"]
    fmt.Println("Яблоки:", apples)

    // Проверка существования ключа
    value, exists := m3["banana"]
    if exists {
        fmt.Printf("Банан найден: %d\n", value)
    }

    // Удаление элемента
    delete(m3, "apple")
    fmt.Println("После удаления:", m3)

    // 5. Особенности
    // Автоинициализация при обращении к несуществующему ключу
    // Возвращает нулевое значение для типа значения
    fmt.Println("Несуществующий ключ:", m3["ghost"]) // 0

    // 6. Итерация по map
    for key, value := range m3 {
        fmt.Printf("%s -> %d\n", key, value)
    }

    // 7. Сравнение map
    // Мапы можно сравнивать только с nil
    fmt.Println("m2 == nil?", m2 == nil) // false
    fmt.Println("m1 == nil?", m1 == nil) // true

    // 8. Передача по ссылке
    modifyMap(m3)
    fmt.Println("После modifyMap:", m3)
}

func modifyMap(m map[string]int) {
    m["modified"] = 100
}
# Разборы практических работ

Материал для преподавателя: ответы к упражнениям, полные эталоны текстовых заданий и разбор проекта для рефакторинга. [Критерии оценивания](../assessment/README.md) опубликованы отдельно.

<a id="practice-13"></a>

## Модуль 13. Организация проекта и библиотеки

В уроках 13.1 и 13.2 ученики видят, как одна программа сохраняет поведение после разбиения по файлам. Практика 13.12 состоит из семи самостоятельных заданий: сначала короткие упражнения на структуру проекта, затем библиотечные функции и итоговая игра. В последнем задании попросите ученика показать путь от числа в списке выстрелов до строки результата и назвать файл, в котором он поменял бы штраф за промах.

### Разминка 1. Импорт расширения

Класс `Team` и расширение `label` объявлены в разных пакетах. Импорт класса позволяет написать `Team("Совы")`. Для вызова расширения из другого пакета нужен собственный импорт. Импорты действуют в пределах файла.

#### Команда - `school/club/Team.kt`

```kotlin
package school.club

data class Team(val name: String)
```

#### Подпись команды - `school/display/TeamLabel.kt`

```kotlin
package school.display

import school.club.Team

fun Team.label(): String = "Команда «$name»"
```

#### Вывод подписи - `school/app/Main.kt`

```kotlin
package school.app

import school.club.Team
import school.display.label

fun main() {
    println(Team("Совы").label())
}
```

Программа выводит `Команда «Совы»`.

### Разминка 2. Доступ к готовой строке

`decorate` объявлена с `private` на верхнем уровне, поэтому ее видит только код в `Score.kt`. Функция `scoreLine` доступна во всем Kotlin-модуле и вызывает `decorate` внутри своего файла. Пакет у обоих файлов общий, поэтому для `scoreLine` достаточно короткого имени.

#### Формат результата - `school/results/Score.kt`

```kotlin
package school.results

private fun decorate(points: Int): String = "[$points]"

internal fun scoreLine(points: Int): String = decorate(points)
```

#### Вывод результата - `school/results/Main.kt`

```kotlin
package school.results

fun main() {
    println(scoreLine(12))
}
```

Программа выводит `[12]`.

### Разминка 3. Псевдоним импорта

У классов разные полные имена, а при двух обычных импортах короткое имя `Card` совпадает. Импорт с `as LibraryCard` дает библиотечной карточке отдельное имя в `Main.kt`. Можно также дать псевдонимы обоим импортам.

#### Игровая карта - `school/game/Card.kt`

```kotlin
package school.game

data class Card(val rank: Int)
```

#### Библиотечная карточка - `school/library/Card.kt`

```kotlin
package school.library

data class Card(val code: Int)
```

#### Использование обеих карточек - `school/app/Main.kt`

```kotlin
package school.app

import school.game.Card
import school.library.Card as LibraryCard

fun main() {
    val gameCard = Card(rank = 7)
    val libraryCard = LibraryCard(code = 42)
    println("${gameCard.rank} / ${libraryCard.code}")
}
```

Программа выводит `7 / 42`.

### Задание 4. Очки за попадание

Файлы ниже составляют одну программу. Для штрафа нужен Double: иначе половина очка потеряется до округления.

#### school/score/Score.kt

~~~kotlin
package school.score

import kotlin.math.abs
import kotlin.math.max
import kotlin.math.roundToInt

private fun distancePenalty(guess: Int, target: Int): Double =
    1.5 * abs(guess - target)

internal fun pointsFor(guess: Int, target: Int): Int =
    max(0, (10 - distancePenalty(guess, target)).roundToInt())
~~~

#### school/app/Main.kt

~~~kotlin
package school.app

import school.score.pointsFor

fun main() {
    val cases = listOf(5 to 5, 5 to 6, 6 to 5, 5 to 7, 1 to 10)
    for ((guess, target) in cases) {
        println(pointsFor(guess, target))
    }
}
~~~

Результаты по порядку: 10, 9, 9, 7, 0. Пары (5, 6) и (6, 5) проверяют симметрию расстояния и округление 8.5 до 9. Пара (1, 10) проверяет нижнюю границу ноль.

### Задание 5. Повторяемая случайность

Один генератор используется для всех трех целей в одной серии. Контрольный генератор создается отдельно и тоже используется три раза подряд.

~~~kotlin
import kotlin.random.Random

fun targetsForRound(random: Random): List<Int> =
    List(3) { random.nextInt(1, 11) }

fun main() {
    val first = targetsForRound(Random(42))
    val second = targetsForRound(Random(42))
    val control = Random(42)
    val expected = List(3) { control.nextInt(1, 11) }

    println(first)
    println(first == second)
    println(first.all { it in 1..10 })
    println(first == expected)
}
~~~

Для Kotlin 2.2.21 первая строка — [4, 1, 2], следующие три — true. Если создавать Random(42) для каждой цели, контрольная проверка не пройдет.

### Задание 6. Момент и длительность

Список готовится до замеров. Сложение и сортировка со сложением измеряются по отдельности, а печать выполняется после них.

~~~kotlin
import java.time.Instant

fun main() {
    val scores = List(100_000) { it % 10 }
    val startedAtMillis = System.currentTimeMillis()

    val sumStartNanos = System.nanoTime()
    val total = scores.sum()
    val sumElapsedNanos = System.nanoTime() - sumStartNanos

    val sortedStartNanos = System.nanoTime()
    val sortedTotal = scores.sorted().sum()
    val sortedElapsedNanos = System.nanoTime() - sortedStartNanos

    println("Начало: " + Instant.ofEpochMilli(startedAtMillis))
    println("Сумма: " + total)
    println("Сумма после сортировки: " + sortedTotal)
    println("Сложение, мс: " + sumElapsedNanos / 1_000_000.0)
    println("Сортировка и сложение, мс: " + sortedElapsedNanos / 1_000_000.0)
}
~~~

Обе суммы всегда равны 450000. Момент и длительности зависят от запуска. currentTimeMillis() дает момент на общей временной шкале, nanoTime() используется только для разности двух показаний в одном процессе. Разовый замер не доказывает, какое действие всегда быстрее: результат зависит от прогрева JVM и нагрузки на компьютер.

### Задание 7. Игра «Мишень»

Это самостоятельный итоговый проект. Здесь функция расчета находится в одном пакете, игра — во втором, точка входа — в третьем. Первая партия измеряется без печати внутри замера; для повтора создается новый генератор с тем же seed.

#### settings.gradle.kts

~~~kotlin
rootProject.name = "target-game"
~~~

#### build.gradle.kts

~~~kotlin
plugins {
    kotlin("jvm") version "2.2.21"
    application
}

repositories {
    mavenCentral()
}

kotlin {
    jvmToolchain(21)
}

application {
    mainClass.set("school.app.MainKt")
}
~~~

Короткая инструкция для README: открыть проект с JDK 21 и запустить задачу Gradle `run`. Если проект сдается архивом, приложить Gradle Wrapper для запуска через `./gradlew run` или `gradlew.bat run`.

#### school/score/Score.kt

~~~kotlin
package school.score

import kotlin.math.abs
import kotlin.math.max
import kotlin.math.roundToInt

private fun distancePenalty(guess: Int, target: Int): Double =
    1.5 * abs(guess - target)

internal fun pointsFor(guess: Int, target: Int): Int =
    max(0, (10 - distancePenalty(guess, target)).roundToInt())
~~~

#### school/game/ShotResult.kt

~~~kotlin
package school.game

data class ShotResult(val guess: Int, val target: Int, val points: Int)
~~~

#### school/game/TargetGame.kt

~~~kotlin
package school.game

import kotlin.random.Random
import school.score.pointsFor

class TargetGame(private val random: Random) {
    fun shoot(guess: Int): ShotResult {
        val target = random.nextInt(1, 11)
        return ShotResult(guess, target, pointsFor(guess, target))
    }
}
~~~

#### school/app/Main.kt

~~~kotlin
package school.app

import java.time.Instant
import kotlin.random.Random
import school.game.ShotResult
import school.game.TargetGame
import school.score.pointsFor

fun play(seed: Int, guesses: List<Int>): List<ShotResult> {
    val game = TargetGame(Random(seed))
    return guesses.map(game::shoot)
}

fun main() {
    val seed = 42
    val guesses = listOf(3, 5, 8)
    val startedAtMillis = System.currentTimeMillis()
    val game = TargetGame(Random(seed))

    val startNanos = System.nanoTime()
    val results = guesses.map(game::shoot)
    val elapsedNanos = System.nanoTime() - startNanos

    println("Мишень. Seed: " + seed)
    results.forEachIndexed { index, shot ->
        println(
            "Выстрел " + (index + 1) + ": выбор " + shot.guess +
                ", цель " + shot.target + ", очки " + shot.points
        )
    }
    println("Итого: " + results.sumOf { it.points })

    val scoreChecks =
        pointsFor(5, 5) == 10 &&
        pointsFor(5, 6) == 9 &&
        pointsFor(1, 10) == 0
    println("Проверки очков: " + scoreChecks)
    println("Повтор партии: " + (results == play(seed, guesses)))
    println("Начало: " + Instant.ofEpochMilli(startedAtMillis))
    println("Длительность, мс: " + elapsedNanos / 1_000_000.0)
}
~~~

На Kotlin 2.2.21 цели первой партии — 4, 1, 2, очки — 9, 4, 1, итог — 14. Обе проверки печатают true. Время меняется от запуска к запуску. При проверке архива или ссылки преподавателю нужны все четыре исходных файла и настройки сборки; папка build/ не нужна.

За задания 1–7 начисляется соответственно 1, 1, 2, 2, 3, 3 и 8 баллов. Для последнего задания подробнее: структура (2), формула и проверки (2), генератор и повтор (2), вывод и время (1), запускаемый проект (1). Всего 20 баллов.

## 14.15. Устойчивый консольный магазин

В практике шесть самостоятельных заданий: четыре коротких, конфигурация со своей причиной сбоя и итоговый магазин. За них начисляется 2, 2, 2, 2, 4 и 12 баллов соответственно, всего 24.

### Задания 1 и 2. Диагностика

**Задание 1.** Исключение `NumberFormatException` сообщает `For input string: "2.5"`. Первая строка своего кода - `Counter.kt:4` в `parseQuantity`. `main` на строке 14 вызвала `handleOrder`, та на строке 9 вызвала `parseQuantity`, а на строке 4 началось преобразование текста в `Int`. В интерактивном меню используй `toIntOrNull()`. Для `null` объясни, что нужно целое число, и вернись к чтению команды. Для прочитанного числа отдельно проверь допустимый диапазон.

**Задание 2.** Верхнее исключение `CatalogConfigException` с сообщением «Не удалось загрузить каталог магазина „Восток“» создано в `Catalog.kt:12` при вызове `load` из `main` на строке 20. Оно называет операцию и конкретный магазин. Причина - `NumberFormatException` с сообщением `For input string: "много"`. Вызов `main:20 → load:10 → преобразование` привел к исходной ошибке. Общий кадр `main` уже есть выше, поэтому в блоке причины он сокращен до `... 1 more`. Для поиска преобразования открой `Catalog.kt:10`. Ноль означает корректно записанный нулевой остаток. Если подставить его вместо поврежденного значения, импорт примет неверные данные и скроет проблему. Ошибка должна сообщить о поврежденной конфигурации, сохранив исходное исключение в `cause`.

### Задания 3 и 4. Обработчики

#### Задание 3. Два известных сбоя

Исходная программа дважды печатает `Сбой`, затем `Тетрадь`. Оба исключения подходят первому `catch (e: Exception)`. В исправлении `try` охватывает разбор индекса и получение элемента. Два точных обработчика дают разные подсказки, а успешная печать выполняется после `try`.

**`B1.kt`**

```kotlin
fun showItem(input: String, items: List<String>) {
    val item = try {
        items[input.toInt()]
    } catch (e: NumberFormatException) {
        println("Номер должен быть целым числом")
        return
    } catch (e: IndexOutOfBoundsException) {
        println("Товара с таким номером нет")
        return
    }
    println(item)
}

fun main() {
    val items = listOf("Тетрадь")
    showItem("первая", items)
    showItem("4", items)
    showItem("0", items)
}
```

Результат.

```text
Номер должен быть целым числом
Товара с таким номером нет
Тетрадь
```

#### Задание 4. Запасное значение

Исходная программа после каждой строки `Чтение завершено` печатает 0. Выход из `finally` подменяет и разобранное число 7, и запасное значение 5. В исправлении результат дает последнее выражение ветви `try` или `catch`, а `finally` сохраняет обязательную печать.

**`B2.kt`**

```kotlin
fun limit(input: String): Int {
    return try {
        input.toInt()
    } catch (e: NumberFormatException) {
        5
    } finally {
        println("Чтение завершено")
    }
}

fun main() {
    println(limit("7"))
    println(limit("семь"))
}
```

Результат.

```text
Чтение завершено
7
Чтение завершено
5
```

### Задание 5. Ошибка конфигурации

Здесь ошибка формата относится к конфигурации, а не к свободному вводу покупателя. Функция сообщает, какой товар и магазин нужно исправить, и сохраняет исходный `NumberFormatException` как причину.

**`Catalog.kt`**

```kotlin
class CatalogConfigException(
    val storeId: String,
    val productCode: String,
    cause: NumberFormatException
) : RuntimeException(
    "Не удалось прочитать остаток $productCode магазина $storeId",
    cause
)

fun readStock(storeId: String, rows: List<String>): Map<String, Int> {
    val stock = linkedMapOf<String, Int>()
    for (row in rows) {
        val code = row.substringBefore('=')
        val text = row.substringAfter('=')
        val quantity = try {
            text.toInt()
        } catch (e: NumberFormatException) {
            throw CatalogConfigException(storeId, code, e)
        }
        stock[code] = quantity
    }
    return stock
}

fun main() {
    println(readStock("Юг", listOf("note=5", "pen=2")))
    try {
        println(readStock("Центр", listOf("note=5", "pen=две")))
    } catch (e: CatalogConfigException) {
        println(e.message)
        println("Причина: ${e.cause?.javaClass?.simpleName}")
    }
}
```

Результат:

```text
{note=5, pen=2}
Не удалось прочитать остаток pen магазина Центр
Причина: NumberFormatException
```

Подмена поврежденной строки нулем сделала бы ошибочный каталог внешне успешным. Передача `cause` сохраняет тип, сообщение и трассировку исходной ошибки.

### Задание 6. Модель и цикл магазина

`Shop.add` защищает прямой вызов через `require`. Свободный остаток вычисляется вычитанием уже выбранного количества из остатка на складе. После сравнения запрос можно безопасно прибавить к корзине. Модель возвращает именованный исход, а цикл команд печатает сообщение.

В `checkout` первый цикл проверяет позиции и стоимость. Произведение двух положительных `Int` помещается в `Long`, если выполнить преобразование до умножения. Накопленная сумма остается в пределах баланса, потому что стоимость очередной позиции сравнивается с остатком бюджета до сложения. Только второй цикл меняет склад. Затем списывается баланс и очищается корзина.

В `runShop` функции чтения и печати передаются параметрами. Обычный запуск использует `readlnOrNull()` и `println()`, а проверка подает строки из списка и собирает ответы в другой список.

**`settings.gradle.kts`**

```kotlin
rootProject.name = "school-shop"
```

**`build.gradle.kts`**

```kotlin
plugins {
    kotlin("jvm") version "2.2.21"
    application
}

repositories {
    mavenCentral()
}

kotlin {
    jvmToolchain(21)
}

application {
    mainClass.set("shop.MainKt")
}
```

**`Shop.kt`**

```kotlin
package shop

data class Product(val id: String, val price: Int, val stock: Int) {
    init {
        require(id.isNotBlank()) { "Код товара не должен быть пустым" }
        require(price > 0) { "Цена товара $id должна быть положительной, получено $price" }
        require(stock >= 0) { "Остаток товара $id должен быть неотрицательным, получено $stock" }
    }
}

sealed class AddResult {
    object Added : AddResult()
    object UnknownProduct : AddResult()
    data class NotEnoughStock(val available: Int) : AddResult()
}

sealed class CheckoutResult {
    data class Paid(val total: Int) : CheckoutResult()
    object EmptyCart : CheckoutResult()
    object InsufficientBalance : CheckoutResult()
}

data class ShopState(
    val stock: Map<String, Int>,
    val cart: Map<String, Int>,
    val balance: Int
)

class Shop(products: List<Product>, initialBalance: Int) {
    init {
        require(initialBalance >= 0) { "Начальный баланс должен быть неотрицательным" }
        require(products.map { it.id }.distinct().size == products.size) {
            "Коды товаров должны быть уникальными"
        }
    }

    private val prices = products.associate { it.id to it.price }
    private val stock = products.associate { it.id to it.stock }.toMutableMap()
    private val cart = mutableMapOf<String, Int>()
    private var balance = initialBalance

    fun state(): ShopState = ShopState(stock.toMap(), cart.toMap(), balance)

    fun add(id: String, quantity: Int): AddResult {
        require(quantity > 0) { "Количество должно быть положительным, получено $quantity" }
        val onShelf = stock[id] ?: return AddResult.UnknownProduct
        val alreadyInCart = cart[id] ?: 0
        val available = onShelf - alreadyInCart
        if (quantity > available) return AddResult.NotEnoughStock(available)

        cart[id] = alreadyInCart + quantity
        return AddResult.Added
    }

    fun clearCart() {
        cart.clear()
    }

    fun checkout(): CheckoutResult {
        if (cart.isEmpty()) return CheckoutResult.EmptyCart

        var total = 0L
        for ((id, quantity) in cart) {
            check(quantity in 1..stock.getValue(id)) { "Некорректное количество товара $id в корзине" }
            val lineCost = prices.getValue(id).toLong() * quantity
            if (lineCost > balance.toLong() - total) {
                return CheckoutResult.InsufficientBalance
            }
            total += lineCost
        }

        for ((id, quantity) in cart) {
            stock[id] = stock.getValue(id) - quantity
        }
        val paid = total.toInt()
        balance -= paid
        cart.clear()
        return CheckoutResult.Paid(paid)
    }
}

fun newDemoShop(): Shop = Shop(
    listOf(Product("note", 30, 5), Product("pen", 70, 2), Product("album", 120, 1)),
    initialBalance = 100
)
```

**`Main.kt`**

```kotlin
package shop

fun main() {
    runShop(newDemoShop(), ::readlnOrNull, ::println)
}

fun runShop(shop: Shop, nextLine: () -> String?, show: (String) -> Unit) {
    show("Команды - add <код> <количество>, checkout, clear, status, exit")
    while (true) {
        val line = nextLine() ?: break
        if (line.isBlank()) {
            show("Введи одну команду")
            continue
        }

        val parts = line.trim().split(' ', '\t').filter { it.isNotEmpty() }
        val command = parts.first()
        if (command == "add") {
            show(addFromCommand(shop, parts))
            continue
        }
        if (command in listOf("checkout", "clear", "status", "exit") && parts.size != 1) {
            show("Введи одну команду")
            continue
        }

        when (command) {
            "checkout" -> show(checkoutMessage(shop.checkout()))
            "clear" -> {
                shop.clearCart()
                show("Корзина очищена")
            }
            "status" -> show(statusMessage(shop.state()))
            "exit" -> break
            else -> show("Неизвестная команда")
        }
    }
    show("Магазин закрыт")
}

private fun addFromCommand(shop: Shop, parts: List<String>): String {
    if (parts.size != 3) return "Формат команды - add <код> <количество>"
    val id = parts[1]
    val quantity = parts[2].toIntOrNull() ?: return "Введи целое число"
    if (quantity <= 0) return "Количество должно быть больше нуля"

    return when (val result = shop.add(id, quantity)) {
        AddResult.Added -> "Добавлено $id, $quantity шт."
        AddResult.UnknownProduct -> "Товар $id не найден"
        is AddResult.NotEnoughStock -> "Можно добавить еще ${result.available} шт."
    }
}

private fun checkoutMessage(result: CheckoutResult): String = when (result) {
    is CheckoutResult.Paid -> "Оплачено ${result.total} ₽"
    CheckoutResult.EmptyCart -> "Корзина пуста"
    CheckoutResult.InsufficientBalance -> "Недостаточно средств"
}

private fun statusMessage(state: ShopState): String =
    "Баланс ${state.balance} ₽. Склад ${state.stock}. Корзина ${state.cart}"
```

#### Ожидаемый диалог

Строки с `>` обозначают ввод.

```text
Команды - add <код> <количество>, checkout, clear, status, exit
> checkout
Корзина пуста
> add eraser 1
Товар eraser не найден
> add note две
Введи целое число
> add note 2
Добавлено note, 2 шт.
> add note 4
Можно добавить еще 3 шт.
> add pen 1
Добавлено pen, 1 шт.
> status
Баланс 100 ₽. Склад {note=5, pen=2, album=1}. Корзина {note=2, pen=1}
> checkout
Недостаточно средств
> status
Баланс 100 ₽. Склад {note=5, pen=2, album=1}. Корзина {note=2, pen=1}
> clear
Корзина очищена
> add note 1
Добавлено note, 1 шт.
> add pen 1
Добавлено pen, 1 шт.
> checkout
Оплачено 100 ₽
> status
Баланс 0 ₽. Склад {note=4, pen=1, album=1}. Корзина {}
> exit
Магазин закрыт
```

#### Проверки

`ShopChecks.kt` запускается через свою функцию `main` вместе с исходниками модели и консоли. Проверки подтверждают сообщения, сравнивают снимки состояния при отказах и проверяют обновленный склад, баланс и пустую корзину после успешной оплаты.

**`ShopChecks.kt`**

```kotlin
package shop

fun main() {
    verifyRefusalsAndPurchase()
    verifyLargeNumbers()
    verifyConsole()
    println("Все сценарии магазина прошли")
}

private fun verifyRefusalsAndPurchase() {
    val shop = newDemoShop()
    val start = ShopState(mapOf("note" to 5, "pen" to 2, "album" to 1), emptyMap(), 100)
    check(shop.state() == start)
    check(shop.checkout() == CheckoutResult.EmptyCart)
    check(shop.state() == start)
    check(shop.add("eraser", 1) == AddResult.UnknownProduct)
    check(shop.state() == start)
    check(shop.add("note", 6) == AddResult.NotEnoughStock(5))
    check(shop.state() == start)

    for (quantity in listOf(0, -1)) {
        val argumentRejected = try {
            shop.add("note", quantity)
            false
        } catch (e: IllegalArgumentException) {
            true
        }
        check(argumentRejected) { "Модель приняла количество $quantity" }
        check(shop.state() == start)
    }

    check(shop.add("note", 1) == AddResult.Added)
    check(shop.add("note", 1) == AddResult.Added)
    val beforeStockRefusal = shop.state()
    check(shop.add("note", 4) == AddResult.NotEnoughStock(3))
    check(shop.state() == beforeStockRefusal)
    check(shop.add("pen", 1) == AddResult.Added)
    val beforePayment = shop.state()
    check(beforePayment == start.copy(cart = mapOf("note" to 2, "pen" to 1)))
    check(shop.checkout() == CheckoutResult.InsufficientBalance)
    check(shop.state() == beforePayment) { "Отказ оплаты изменил состояние магазина" }

    shop.clearCart()
    check(shop.state() == start)
    check(shop.add("note", 1) == AddResult.Added)
    check(shop.add("pen", 1) == AddResult.Added)
    check(shop.checkout() == CheckoutResult.Paid(100))
    val afterPayment = ShopState(mapOf("note" to 4, "pen" to 1, "album" to 1), emptyMap(), 0)
    check(shop.state() == afterPayment)
}

private fun verifyLargeNumbers() {
    val shop = Shop(listOf(Product("large", 1_500_000_000, Int.MAX_VALUE)), Int.MAX_VALUE)
    check(shop.add("large", 2) == AddResult.Added)
    val before = shop.state()
    check(shop.add("large", Int.MAX_VALUE) == AddResult.NotEnoughStock(Int.MAX_VALUE - 2))
    check(shop.state() == before)
    check(shop.checkout() == CheckoutResult.InsufficientBalance)
    check(shop.state() == before)
}

private fun verifyConsole() {
    val shop = newDemoShop()
    val start = shop.state()
    val invalidInput = listOf(
        "", "add", "add note 1 extra", "add note две", "add note 0", "add note -1",
        "add note 2147483648", "unknown argument", "exit now", "status"
    )
    val invalidOutput = play(shop, invalidInput)
    check(invalidOutput == listOf(
        "Команды - add <код> <количество>, checkout, clear, status, exit",
        "Введи одну команду",
        "Формат команды - add <код> <количество>",
        "Формат команды - add <код> <количество>",
        "Введи целое число",
        "Количество должно быть больше нуля",
        "Количество должно быть больше нуля",
        "Введи целое число",
        "Неизвестная команда",
        "Введи одну команду",
        "Баланс 100 ₽. Склад {note=5, pen=2, album=1}. Корзина {}",
        "Магазин закрыт"
    ))
    check(shop.state() == start)

    val validOutput = play(shop, listOf(
        "checkout",
        "add eraser 1",
        "add note две",
        "add note 2",
        "add note 4",
        "add pen 1",
        "status",
        "checkout",
        "status",
        "clear",
        "  add\tnote   1  ",
        "add pen 1",
        "checkout",
        "status",
        "exit"
    ))
    check(validOutput == listOf(
        "Команды - add <код> <количество>, checkout, clear, status, exit",
        "Корзина пуста",
        "Товар eraser не найден",
        "Введи целое число",
        "Добавлено note, 2 шт.",
        "Можно добавить еще 3 шт.",
        "Добавлено pen, 1 шт.",
        "Баланс 100 ₽. Склад {note=5, pen=2, album=1}. Корзина {note=2, pen=1}",
        "Недостаточно средств",
        "Баланс 100 ₽. Склад {note=5, pen=2, album=1}. Корзина {note=2, pen=1}",
        "Корзина очищена",
        "Добавлено note, 1 шт.",
        "Добавлено pen, 1 шт.",
        "Оплачено 100 ₽",
        "Баланс 0 ₽. Склад {note=4, pen=1, album=1}. Корзина {}",
        "Магазин закрыт"
    ))
    check(shop.state() == ShopState(mapOf("note" to 4, "pen" to 1, "album" to 1), emptyMap(), 0))
}

private fun play(shop: Shop, lines: List<String>): List<String> {
    val input = lines.iterator()
    val output = mutableListOf<String>()
    runShop(shop, {
        if (input.hasNext()) input.next() else null
    }, { output.add(it) })
    return output
}
```

При успешном выполнении проверок появится строка `Все сценарии магазина прошли`.

<a id="practice-15"></a>
## Модуль 15. Проектирование и рефакторинг

[Условие практики](../15-design/15.14.md) · [Стартовый проект](../15-design/practice/starter) · [Разобранное решение](../15-design/practice/solution)

### Как провести практику

Запустите стартовый проект с классом и предложите открыть только `Main.kt`. Дайте ученикам два требования: поменять подпись в сообщении и уменьшить предел скидки. Попросите показать участки, которые затронет каждое. Обсудите результат, если предел обновили лишь в предварительном расчете. После этого верните исходное требование и запустите `test`. Пусть каждый запишет исходный вывод и начнет с одной небольшой правки.

Удобная разбивка работы · 10 минут на чтение и запуск, 35-45 минут на изменение устройства, 10 минут на проверку и объяснение, оставшееся время на проценты. К расширению переходят после проверки рефакторинга; обе части входят в сдаваемую работу.

### Разбор решения по шагам

1. **Общий расчет.** В старте `quote` и `buy` независимо проверяют количество, товар, наличие, диапазон произведения и вычисляют цену. Удобно сначала направить `buy` через `quote` и на успехе оставить проверку баланса и обновление остатка. Это одна правка, которую можно проверить всеми исходными тестами. Она устраняет риск расхождения двух цен и двух порядков проверок.
2. **Представление.** `Shop.message` из старта становится приватной функцией рядом с точкой входа. Тот же результат покупки можно показывать в разных форматах. В демонстрации обе строки цены и причина отказа совпадают со стартовым проектом. Для нового оформления достаточно данных `OrderResult`. [Main.kt](../15-design/practice/solution/src/main/kotlin/shop/Main.kt).
3. **Состояние.** `Stock` владеет остатками и держит проверку и изменение рядом. `find` возвращает неизменяемую запись `StockItem` с остатком на момент чтения. `take` заменяет запись с обновленным количеством. `Wallet` отказывает при нехватке денег, исключает отрицательный аргумент и не открывает запись баланса. Эти части используют конкретные типы. В задаче для них есть по одной понятной реализации. [Stock.kt](../15-design/practice/solution/src/main/kotlin/shop/Stock.kt), [Wallet.kt](../15-design/practice/solution/src/main/kotlin/shop/Wallet.kt).
4. **Сценарий.** `Shop` проверяет исходный запрос и порядок действий. Покупка повторно считает цену по наличию на момент вызова. После успешного расчета она списывает итог, затем выдает подтвержденное количество. При отказе расчета оба состояния еще прежние. При нехватке денег `tryDebit` возвращает `false` до записи, и выдача не вызывается. Списание и выдача рассматриваются в учебном последовательном сценарии. Вызовы склада не перемежаются с другими покупками, а цены вычисляются правилами без побочных эффектов. При параллельных кассах потребовался бы иной механизм согласованного обновления. [Shop.kt](../15-design/practice/solution/src/main/kotlin/shop/Shop.kt).
5. **Скидки.** `DiscountRule` обещает принять любую неотрицательную исходную сумму и предложить неотрицательную скидку без изменения состояния. Превышение предложения над суммой допустимо. `PriceCalculator` централизованно применяет `minOf(proposal, subtotal, 5_000L)`. Правила подключаются в `newShop` рядом с `main`. Так общая политика ограничения сохраняется при появлении независимой формулы. Проверка с `check` сигнализирует о нарушении обязательства самим правилом. [Discount.kt](../15-design/practice/solution/src/main/kotlin/shop/Discount.kt).
6. **Расширение.** Появляются `PercentageDiscount`, новый ключ `Promotion.PERCENTAGE` и запись в таблице правил при сборке. Тела `quote`, `buy` и `calculate` сохраняются. Формула разбивает исходную сумму на сотни и остаток. Первая часть произведения помещается в `Long`, потому что процент не больше 100. Остаток меньше 100, поэтому и его произведение помещается. Сложение дает округленную вниз долю, не превышающую исходную сумму. В `PriceCalculator` общий предел применяется после вычисления.

Пункты 1-5 можно провести с двумя исходными значениями перечисления. Готовый проект показывает состояние после пункта 6. Публичная функция `newShop` служит общей точкой сборки, поэтому один и тот же исходный класс тестов работает с обоими устройствами.

### Запуск и ожидаемые проверки

Откройте каждый каталог Gradle отдельно и запустите из него `./gradlew test` и `./gradlew run`. В Windows PowerShell используйте `.\gradlew.bat test` и `.\gradlew.bat run`. Для стартового проекта ожидаются 11 прошедших тестов, для решения - 15. Демонстрационный сценарий в обоих случаях использует два исходных режима.

| Сценарий | Наблюдаемый результат |
| --- | --- |
| Предварительный расчет двух тетрадей по 6000 с ярмаркой, исходно четыре тетради и 20000 на балансе | Сумма 12000, скидка 5000, итог 7000. Остаток 4, баланс 20000 |
| Купить по предыдущей цене при балансе ровно 7000 | Итог 7000, остаток 2, баланс 0 |
| Попробовать купить при балансе 6999 | `INSUFFICIENT_FUNDS`, остаток 4, баланс 6999 |
| Запросить 0 единиц, неизвестный товар или больше доступного | `INVALID_QUANTITY`, `UNKNOWN_ITEM` или `OUT_OF_STOCK` соответственно, состояние сохранено |
| Купить позицию по 2000 на ярмарке | Скидка 2000, итог 0, количество уменьшается. При цене 6000 скидка составляет 5000 |
| Запросить две единицы по `Long.MAX_VALUE` при остатке 2 | `AMOUNT_OVERFLOW`, баланс и остаток сохраняются. При количестве 1 и достаточном балансе обычная покупка проходит |
| Купить `Int.MAX_VALUE` единиц по 2 копейки, если столько есть | Сумма 4294967294, расчет и списание выполняются в `Long`, остаток 0 |
| Купить по акции 15 процентов товар за 999 при балансе 1000 | Скидка 149, итог 850, остаток уменьшается на 1, баланс 150 |
| Купить одну единицу за `Long.MAX_VALUE` по акции 15 процентов | Скидка 5000, произведение не переполняется, баланс уменьшается на итоговую сумму |

Общие тесты закрепляют исходные обещания. Тесты процентной скидки дополнительно проверяют округление, границу на большом числе, недопустимые проценты и общий контракт для нескольких реализаций. Проверка контракта показывает наблюдаемое свойство, а проверка округления дает конкретное значение. Код тестов использует внешние операции, поэтому изменения внутренних функций не требуют переписывать исходные ожидания. [ShopRegressionTest.kt](../15-design/practice/starter/src/test/kotlin/shop/ShopRegressionTest.kt), [PercentageDiscountTest.kt](../15-design/practice/solution/src/test/kotlin/shop/PercentageDiscountTest.kt).

### Критерии оценки

[Таблица критериев](../assessment/README.md#practice-15).

За вторую обязательную часть - 3 балла за процентную скидку: один за правильное округление и предел, один за тесты нового поведения, один за безопасное вычисление на больших значениях. Всего - 13 баллов. Полный балл за рефакторинг доступен с одним `when` в общем расчете, если ученик может назвать условия применения и показать, что новое правило добавится в одном месте. Оценивайте ясность решения по сценариям и цене изменений. Интерфейсы склада и кошелька полезно обсуждать, если у них появились самостоятельные клиенты или новые реализации.

### Ответы для короткого обсуждения

| Урок | Что должно прозвучать |
| --- | --- |
| 15.1-15.3 | Найти общую формулу, сохранить защиту остатка возле данных и отделить видимые строки от правила цены. Три связанных метода склада могут жить вместе. |
| 15.4-15.5 | Общее вычисление ограничивает предложение скидки. Наследник сохраняет допустимые входы, результат и состояние согласно договоренности. Выдача меньшего количества при `true` нарушает постусловие. |
| 15.6-15.7 | Снимку подходит интерфейс просмотра. Внедрение через конструктор передает объект снаружи, а зависимость от интерфейса позволяет менять реализации без правки сценария. |
| 15.8-15.10 | Объединяются места с одним правилом, а похожие надписи для разных задач могут меняться отдельно. Дополнительные способы расширения оправдывают подтвержденными требованиями. |
| 15.11-15.13 | Сначала сохраняем поведение, затем меняем его по отдельному запросу. Тест ожидаемого итога и тест диапазона ловят разные ошибки. Количество интерфейсов не измеряет качество. |
| 15.14 | Покупатель с балансом на копейку меньше итога получает отказ. Проверяем как причину, так и оба исходных состояния. |

[Руководство по практикам](README.md) · [Программа курса](../README.md)

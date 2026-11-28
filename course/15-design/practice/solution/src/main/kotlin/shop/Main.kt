package shop

fun newShop(items: List<StockItem>, initialBalance: Long): Shop {
    val rules = mapOf(
        Promotion.REGULAR to NoDiscount,
        Promotion.SCHOOL_FAIR to FixedDiscount(5_000),
        Promotion.PERCENTAGE to PercentageDiscount(15)
    )
    return Shop(Stock(items), Wallet(initialBalance), PriceCalculator(rules))
}

private fun message(result: OrderResult): String = when (result) {
    is OrderResult.Priced -> "К оплате: ${result.price.total} коп. Скидка: ${result.price.discount} коп."
    is OrderResult.Rejected -> "Отказ: ${result.reason}"
}

fun main() {
    val shop = newShop(listOf(StockItem("тетрадь", 6_000, 4)), 20_000)
    println(message(shop.quote("тетрадь", 2, Promotion.SCHOOL_FAIR)))
    println(message(shop.buy("тетрадь", 2, Promotion.SCHOOL_FAIR)))
    println("Баланс: ${shop.balance} коп. Остаток: ${shop.unitsLeft("тетрадь")}.")
    println(message(shop.buy("тетрадь", 3, Promotion.REGULAR)))
}

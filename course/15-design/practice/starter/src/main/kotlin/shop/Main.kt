package shop

enum class Promotion {
    REGULAR, SCHOOL_FAIR
}

class Shop(items: List<StockItem>, initialBalance: Long) {
    private val itemsByCode = items.associateBy { it.code }.toMutableMap()

    var balance: Long = initialBalance
        private set

    init {
        require(initialBalance >= 0)
        require(itemsByCode.size == items.size)
    }

    fun unitsLeft(code: String): Int? = itemsByCode[code]?.units

    fun quote(code: String, quantity: Int, promotion: Promotion): OrderResult {
        if (quantity <= 0) return OrderResult.Rejected(Refusal.INVALID_QUANTITY)
        val item = itemsByCode[code] ?: return OrderResult.Rejected(Refusal.UNKNOWN_ITEM)
        if (quantity > item.units) return OrderResult.Rejected(Refusal.OUT_OF_STOCK)
        if (item.unitPrice > Long.MAX_VALUE / quantity) {
            return OrderResult.Rejected(Refusal.AMOUNT_OVERFLOW)
        }

        val subtotal = item.unitPrice * quantity
        val discount = when (promotion) {
            Promotion.REGULAR -> 0L
            Promotion.SCHOOL_FAIR -> minOf(subtotal, 5_000L)
        }
        return OrderResult.Priced(Price(subtotal, discount))
    }

    fun buy(code: String, quantity: Int, promotion: Promotion): OrderResult {
        if (quantity <= 0) return OrderResult.Rejected(Refusal.INVALID_QUANTITY)
        val item = itemsByCode[code] ?: return OrderResult.Rejected(Refusal.UNKNOWN_ITEM)
        if (quantity > item.units) return OrderResult.Rejected(Refusal.OUT_OF_STOCK)
        if (item.unitPrice > Long.MAX_VALUE / quantity) {
            return OrderResult.Rejected(Refusal.AMOUNT_OVERFLOW)
        }

        val subtotal = item.unitPrice * quantity
        val discount = when (promotion) {
            Promotion.REGULAR -> 0L
            Promotion.SCHOOL_FAIR -> minOf(subtotal, 5_000L)
        }
        val price = Price(subtotal, discount)
        if (price.total > balance) return OrderResult.Rejected(Refusal.INSUFFICIENT_FUNDS)

        balance -= price.total
        itemsByCode[code] = item.copy(units = item.units - quantity)
        return OrderResult.Priced(price)
    }

    fun message(result: OrderResult): String = when (result) {
        is OrderResult.Priced -> "К оплате: ${result.price.total} коп. Скидка: ${result.price.discount} коп."
        is OrderResult.Rejected -> "Отказ: ${result.reason}"
    }
}

fun newShop(items: List<StockItem>, initialBalance: Long): Shop = Shop(items, initialBalance)

fun main() {
    val shop = newShop(listOf(StockItem("тетрадь", 6_000, 4)), 20_000)
    println(shop.message(shop.quote("тетрадь", 2, Promotion.SCHOOL_FAIR)))
    println(shop.message(shop.buy("тетрадь", 2, Promotion.SCHOOL_FAIR)))
    println("Баланс: ${shop.balance} коп. Остаток: ${shop.unitsLeft("тетрадь")}.")
    println(shop.message(shop.buy("тетрадь", 3, Promotion.REGULAR)))
}

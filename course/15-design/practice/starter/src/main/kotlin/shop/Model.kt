package shop

data class StockItem(val code: String, val unitPrice: Long, val units: Int) {
    init {
        require(code.isNotBlank())
        require(unitPrice >= 0)
        require(units >= 0)
    }
}

data class Price(val subtotal: Long, val discount: Long) {
    init {
        require(subtotal >= 0)
        require(discount in 0..subtotal)
    }

    val total: Long
        get() = subtotal - discount
}

enum class Refusal {
    INVALID_QUANTITY,
    UNKNOWN_ITEM,
    OUT_OF_STOCK,
    AMOUNT_OVERFLOW,
    INSUFFICIENT_FUNDS
}

sealed class OrderResult {
    data class Priced(val price: Price) : OrderResult()
    data class Rejected(val reason: Refusal) : OrderResult()
}

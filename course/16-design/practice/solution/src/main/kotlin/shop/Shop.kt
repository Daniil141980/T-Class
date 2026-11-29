package shop

class Shop(
    private val stock: Stock,
    private val wallet: Wallet,
    private val prices: PriceCalculator
) {
    val balance: Long
        get() = wallet.balance

    fun unitsLeft(code: String): Int? = stock.find(code)?.units

    fun quote(code: String, quantity: Int, promotion: Promotion): OrderResult {
        if (quantity <= 0) return OrderResult.Rejected(Refusal.INVALID_QUANTITY)
        val item = stock.find(code) ?: return OrderResult.Rejected(Refusal.UNKNOWN_ITEM)
        if (quantity > item.units) return OrderResult.Rejected(Refusal.OUT_OF_STOCK)
        if (item.unitPrice > Long.MAX_VALUE / quantity) {
            return OrderResult.Rejected(Refusal.AMOUNT_OVERFLOW)
        }

        return OrderResult.Priced(prices.calculate(item.unitPrice * quantity, promotion))
    }

    fun buy(code: String, quantity: Int, promotion: Promotion): OrderResult {
        val result = quote(code, quantity, promotion)
        if (result is OrderResult.Priced) {
            if (!wallet.tryDebit(result.price.total)) {
                return OrderResult.Rejected(Refusal.INSUFFICIENT_FUNDS)
            }
            stock.take(code, quantity)
        }
        return result
    }
}

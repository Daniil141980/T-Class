package shop

class Stock(items: List<StockItem>) {
    private val itemsByCode = items.associateBy { it.code }.toMutableMap()

    init {
        require(itemsByCode.size == items.size)
    }

    fun find(code: String): StockItem? = itemsByCode[code]

    fun take(code: String, quantity: Int) {
        val item = itemsByCode.getValue(code)
        require(quantity in 1..item.units)
        itemsByCode[code] = item.copy(units = item.units - quantity)
    }
}

package shop

enum class Promotion {
    REGULAR, SCHOOL_FAIR, PERCENTAGE
}

interface DiscountRule {
    /**
     * Вычисляет предложенную скидку в копейках без изменения состояния.
     * Принимает любую неотрицательную исходную сумму и возвращает неотрицательное число.
     * Общие границы скидки применяет расчет цены.
     */
    fun proposedDiscount(subtotal: Long): Long
}

object NoDiscount : DiscountRule {
    override fun proposedDiscount(subtotal: Long): Long = 0L
}

class FixedDiscount(private val amount: Long) : DiscountRule {
    init {
        require(amount >= 0)
    }

    override fun proposedDiscount(subtotal: Long): Long = amount
}

class PercentageDiscount(private val percent: Int) : DiscountRule {
    init {
        require(percent in 0..100)
    }

    override fun proposedDiscount(subtotal: Long): Long {
        // Делим до умножения, чтобы промежуточный результат поместился в Long.
        return subtotal / 100 * percent + subtotal % 100 * percent / 100
    }
}

class PriceCalculator(rules: Map<Promotion, DiscountRule>) {
    private val rules = rules.toMap()

    init {
        require(this.rules.keys.containsAll(Promotion.entries))
    }

    fun calculate(subtotal: Long, promotion: Promotion): Price {
        require(subtotal >= 0)
        val proposal = rules.getValue(promotion).proposedDiscount(subtotal)
        check(proposal >= 0)
        return Price(subtotal, minOf(proposal, subtotal, 5_000L))
    }
}

package shop

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertTrue

class PercentageDiscountTest {
    @Test
    fun percentageRoundsDiscountDownToWholeKopecks() {
        val shop = newShop(listOf(StockItem("ручка", 999, 1)), 1_000)
        assertEquals(
            OrderResult.Priced(Price(subtotal = 999, discount = 149)),
            shop.buy("ручка", 1, Promotion.PERCENTAGE)
        )
        assertEquals(150L, shop.balance)
        assertEquals(0, shop.unitsLeft("ручка"))
    }

    @Test
    fun percentageUsesTheCommonCapWithoutOverflow() {
        val ordinary = newShop(listOf(StockItem("тетрадь", 80_000, 1)), 80_000)
        assertEquals(
            OrderResult.Priced(Price(subtotal = 80_000, discount = 5_000)),
            ordinary.quote("тетрадь", 1, Promotion.PERCENTAGE)
        )

        val shop = newShop(listOf(StockItem("редкость", Long.MAX_VALUE, 1)), Long.MAX_VALUE)
        assertEquals(
            OrderResult.Priced(Price(subtotal = Long.MAX_VALUE, discount = 5_000)),
            shop.buy("редкость", 1, Promotion.PERCENTAGE)
        )
        assertEquals(5_000L, shop.balance)
        assertEquals(0, shop.unitsLeft("редкость"))
    }

    @Test
    fun invalidPercentagesAreRejectedWhenRuleIsCreated() {
        for (percent in listOf(-1, 101)) {
            assertFailsWith<IllegalArgumentException> { PercentageDiscount(percent) }
        }
    }

    @Test
    fun everyRuleAcceptsNonNegativeSubtotalsAndProposesANonNegativeDiscount() {
        val rules = listOf(NoDiscount, FixedDiscount(5_000), PercentageDiscount(15))
        for (rule in rules) {
            for (subtotal in listOf(0L, 1L, 999L, 100_000L, Long.MAX_VALUE)) {
                val result = rule.proposedDiscount(subtotal)
                assertTrue(result >= 0, "Предложенная скидка при сумме $subtotal")
                assertEquals(result, rule.proposedDiscount(subtotal))
            }
        }
        assertEquals(Long.MAX_VALUE, PercentageDiscount(100).proposedDiscount(Long.MAX_VALUE))
    }
}

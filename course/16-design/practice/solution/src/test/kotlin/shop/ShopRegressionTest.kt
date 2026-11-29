package shop

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class ShopRegressionTest {
    private fun shop(balance: Long = 20_000): Shop =
        newShop(listOf(StockItem("тетрадь", 6_000, 4)), balance)

    @Test
    fun quoteDoesNotSpendMoneyOrReserveStock() {
        val shop = shop()
        assertEquals(
            OrderResult.Priced(Price(subtotal = 12_000, discount = 5_000)),
            shop.quote("тетрадь", 2, Promotion.SCHOOL_FAIR)
        )
        assertEquals(20_000L, shop.balance)
        assertEquals(4, shop.unitsLeft("тетрадь"))
    }

    @Test
    fun purchaseChargesFinalPriceAndRemovesUnits() {
        val shop = shop(7_000)
        val quoted = shop.quote("тетрадь", 2, Promotion.SCHOOL_FAIR)

        assertEquals(OrderResult.Priced(Price(12_000, 5_000)), quoted)
        assertEquals(quoted, shop.buy("тетрадь", 2, Promotion.SCHOOL_FAIR))
        assertEquals(0L, shop.balance)
        assertEquals(2, shop.unitsLeft("тетрадь"))
    }

    @Test
    fun regularPriceAndRepeatedPurchasesUseCurrentState() {
        val shop = shop()
        repeat(3) {
            assertEquals(
                OrderResult.Priced(Price(6_000, 0)),
                shop.buy("тетрадь", 1, Promotion.REGULAR)
            )
        }
        assertEquals(
            OrderResult.Rejected(Refusal.INSUFFICIENT_FUNDS),
            shop.buy("тетрадь", 1, Promotion.REGULAR)
        )
        assertEquals(2_000L, shop.balance)
        assertEquals(1, shop.unitsLeft("тетрадь"))
    }

    @Test
    fun invalidQuantitiesLeaveStateUnchanged() {
        val shop = shop()
        for (quantity in listOf(Int.MIN_VALUE, -1, 0)) {
            val refusal = OrderResult.Rejected(Refusal.INVALID_QUANTITY)
            for (code in listOf("тетрадь", "нет-такого-товара")) {
                assertEquals(refusal, shop.quote(code, quantity, Promotion.REGULAR))
                assertEquals(refusal, shop.buy(code, quantity, Promotion.REGULAR))
            }
            assertEquals(20_000L, shop.balance)
            assertEquals(4, shop.unitsLeft("тетрадь"))
        }
    }

    @Test
    fun unknownProductLeavesStateUnchanged() {
        val shop = shop()
        val refusal = OrderResult.Rejected(Refusal.UNKNOWN_ITEM)
        assertEquals(refusal, shop.quote("ручка", 1, Promotion.REGULAR))
        assertEquals(refusal, shop.buy("ручка", 1, Promotion.REGULAR))
        assertEquals(20_000L, shop.balance)
        assertEquals(4, shop.unitsLeft("тетрадь"))
        assertEquals(null, shop.unitsLeft("ручка"))
    }

    @Test
    fun insufficientStockLeavesStateUnchanged() {
        val shop = shop()
        val refusal = OrderResult.Rejected(Refusal.OUT_OF_STOCK)
        for (quantity in listOf(5, Int.MAX_VALUE)) {
            assertEquals(refusal, shop.quote("тетрадь", quantity, Promotion.REGULAR))
            assertEquals(refusal, shop.buy("тетрадь", quantity, Promotion.REGULAR))
            assertEquals(20_000L, shop.balance)
            assertEquals(4, shop.unitsLeft("тетрадь"))
        }

        // Stock shortage has priority over an overflowing multiplication.
        val scarce = newShop(listOf(StockItem("редкость", Long.MAX_VALUE, 1)), Long.MAX_VALUE)
        assertEquals(refusal, scarce.quote("редкость", 2, Promotion.REGULAR))
        assertEquals(refusal, scarce.buy("редкость", 2, Promotion.REGULAR))
        assertEquals(Long.MAX_VALUE, scarce.balance)
        assertEquals(1, scarce.unitsLeft("редкость"))
    }

    @Test
    fun insufficientFundsDoNotRemoveGoods() {
        val shop = shop(6_999)
        assertEquals(
            OrderResult.Priced(Price(12_000, 5_000)),
            shop.quote("тетрадь", 2, Promotion.SCHOOL_FAIR)
        )
        assertEquals(
            OrderResult.Rejected(Refusal.INSUFFICIENT_FUNDS),
            shop.buy("тетрадь", 2, Promotion.SCHOOL_FAIR)
        )
        assertEquals(6_999L, shop.balance)
        assertEquals(4, shop.unitsLeft("тетрадь"))
    }

    @Test
    fun discountIsCappedBySubtotalAndFiveThousand() {
        for (unitPrice in listOf(0L, 2_000L, 5_000L, 6_000L)) {
            val shop = newShop(listOf(StockItem("значок", unitPrice, 1)), 10_000)
            val expected = Price(unitPrice, minOf(unitPrice, 5_000L))
            assertEquals(OrderResult.Priced(expected), shop.quote("значок", 1, Promotion.SCHOOL_FAIR))
            assertEquals(OrderResult.Priced(expected), shop.buy("значок", 1, Promotion.SCHOOL_FAIR))
            assertEquals(10_000L - expected.total, shop.balance)
            assertEquals(0, shop.unitsLeft("значок"))
        }
    }

    @Test
    fun checkedMultiplicationRejectsOverflowBeforeChangingState() {
        val shop = newShop(listOf(StockItem("редкость", Long.MAX_VALUE, 2)), Long.MAX_VALUE)
        val refusal = OrderResult.Rejected(Refusal.AMOUNT_OVERFLOW)
        assertEquals(refusal, shop.quote("редкость", 2, Promotion.SCHOOL_FAIR))
        assertEquals(refusal, shop.buy("редкость", 2, Promotion.SCHOOL_FAIR))
        assertEquals(Long.MAX_VALUE, shop.balance)
        assertEquals(2, shop.unitsLeft("редкость"))
        assertEquals(
            OrderResult.Priced(Price(Long.MAX_VALUE, 0)),
            shop.buy("редкость", 1, Promotion.REGULAR)
        )
        assertEquals(0L, shop.balance)
        assertEquals(1, shop.unitsLeft("редкость"))
    }

    @Test
    fun largestQuantityCanBeSoldWhenSubtotalFits() {
        val shop = newShop(listOf(StockItem("лист", 2, Int.MAX_VALUE)), Long.MAX_VALUE)
        val subtotal = 4_294_967_294L
        assertEquals(
            OrderResult.Priced(Price(subtotal, 0)),
            shop.buy("лист", Int.MAX_VALUE, Promotion.REGULAR)
        )
        assertEquals(Long.MAX_VALUE - subtotal, shop.balance)
        assertEquals(0, shop.unitsLeft("лист"))
    }

    @Test
    fun invalidInitialStateIsRejected() {
        assertFailsWith<IllegalArgumentException> { StockItem("", 100, 1) }
        assertFailsWith<IllegalArgumentException> { StockItem("   ", 100, 1) }
        assertFailsWith<IllegalArgumentException> { StockItem("ручка", -1, 1) }
        assertFailsWith<IllegalArgumentException> { StockItem("ручка", 100, -1) }
        assertFailsWith<IllegalArgumentException> { shop(-1) }
        assertFailsWith<IllegalArgumentException> { Price(100, -1) }
        assertFailsWith<IllegalArgumentException> { Price(100, 101) }

        val item = StockItem("ручка", 100, 1)
        assertFailsWith<IllegalArgumentException> { newShop(listOf(item, item), 0) }
    }
}

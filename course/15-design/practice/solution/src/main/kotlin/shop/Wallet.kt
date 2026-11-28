package shop

class Wallet(initialBalance: Long) {
    var balance: Long = initialBalance
        private set

    init {
        require(initialBalance >= 0)
    }

    fun tryDebit(amount: Long): Boolean {
        require(amount >= 0)
        if (amount > balance) return false
        balance -= amount
        return true
    }
}

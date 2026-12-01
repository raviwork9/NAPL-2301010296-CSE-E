fun String.countVowels(): Int {
    var count = 0
    for (ch in this.lowercase()) {
        if (ch == 'a' || ch == 'e' || ch == 'i' || ch == 'o' || ch == 'u') {
            count++
        }
    }
    return count
}

fun Int.isEven(): Boolean {
    return this % 2 == 0
}

fun safeLength(text: String?): Int {
    return text?.length ?: 0
}

fun main() {
    println("Kotlin Programming".countVowels())
    println(10.isEven())
    println(7.isEven())
    println(safeLength("Hello"))
    println(safeLength(null))
}
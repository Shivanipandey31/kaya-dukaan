package com.kayadukaan.app.data.auth

/**
 * Indian mobile numbers, read the same way the server reads them: any spaces, dashes or a +91 /
 * 0 prefix are dropped, and what is left must be 10 digits starting with 6 to 9.
 */
object Phone {
    private const val DEVANAGARI_ZERO = '०'

    /** The 10-digit number, or null when [input] is not an Indian mobile number. */
    fun normalize(input: String): String? {
        val digits = buildString {
            for (c in input) {
                when (c) {
                    in '0'..'9' -> append(c)
                    in DEVANAGARI_ZERO..(DEVANAGARI_ZERO + 9) -> append('0' + (c - DEVANAGARI_ZERO))
                }
            }
        }.trimStart('0')
        val local = when {
            digits.length == 10 -> digits
            digits.length == 12 && digits.startsWith("91") -> digits.substring(2)
            else -> return null
        }
        return local.takeIf { it[0] in '6'..'9' }
    }

    fun isValid(input: String) = normalize(input) != null

    /** Keeps what a phone field may hold: digits, and a leading + for +91. */
    fun clean(input: String): String {
        val kept = input.filterIndexed { i, c -> c.isDigit() || c == ' ' || (c == '+' && i == 0) }
        return kept.take(16)
    }
}

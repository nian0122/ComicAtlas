package eu.kanade.tachiyomi.network

import java.io.IOException

/** 挑战处理失败类别；协议层按 code 区分原因，对外文案固定。 */
enum class ChallengeFailure(val code: String) {
    DISABLED("CHALLENGE_DISABLED"),
    SOLVER_UNREACHABLE("CHALLENGE_SOLVER_UNREACHABLE"),
    UNRESOLVED("CHALLENGE_UNRESOLVED"),
}

class ChallengeException(val failure: ChallengeFailure, message: String) : IOException(message)

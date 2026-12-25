package android.content

import org.json.JSONArray
import org.json.JSONObject
import java.io.File

/** SharedPreferences persisted as one JSON object per preferences name. */
class FileSharedPreferences(private val file: File) : SharedPreferences {
    private val values: MutableMap<String, Any?> = load()

    private fun load(): MutableMap<String, Any?> {
        // Before 7.2.1 the Windows app couldn't replace this file (a rename onto an existing file fails there),
        // so its newest settings were left in the .tmp file: take them when that's newer.
        val tmp = File(file.path + ".tmp")
        val source = if (tmp.isFile && tmp.length() > 0 && (!file.exists() || tmp.lastModified() >= file.lastModified()) &&
            runCatching { JSONObject(tmp.readText()) }.isSuccess) tmp else file
        if (!source.exists()) return LinkedHashMap()
        val json = JSONObject(source.readText())
        return json.keySet().associateWithTo(LinkedHashMap()) { key ->
            when (val v = json.get(key)) {
                is JSONArray -> v.map { it.toString() }.toSet()
                JSONObject.NULL -> null
                else -> v
            }
        }
    }

    /**
     * Writes the file; false when it couldn't be. On Windows an antivirus or the search indexer can hold the file for
     * a moment (AccessDeniedException), which crashed the app: it's tried again a few times, briefly. If it still
     * fails, the newest values stay in memory and in the .tmp file, which [load] takes next time when it's newer.
     */
    @Synchronized
    private fun save(): Boolean {
        val tmp = File(file.path + ".tmp")
        val text = JSONObject(values).toString(2)
        var last: Exception? = null
        for (attempt in 0 until 5) {
            if (attempt > 0) Thread.sleep(10L shl attempt)
            try {
                file.parentFile.mkdirs()
                tmp.writeText(text)
                java.nio.file.Files.move(tmp.toPath(), file.toPath(), java.nio.file.StandardCopyOption.REPLACE_EXISTING)
                return true
            } catch (e: java.io.IOException) {
                last = e
            }
        }
        System.err.println("W/prefs: couldn't save ${file.name}: $last")
        return false
    }

    @Synchronized override fun getAll(): Map<String, *> = HashMap(values)
    @Synchronized override fun getString(key: String, defValue: String?) = values[key] as? String ?: defValue
    @Suppress("UNCHECKED_CAST")
    @Synchronized override fun getStringSet(key: String, defValues: Set<String>?) = values[key] as? Set<String> ?: defValues
    @Synchronized override fun getInt(key: String, defValue: Int) = (values[key] as? Number)?.toInt() ?: defValue
    @Synchronized override fun getLong(key: String, defValue: Long) = (values[key] as? Number)?.toLong() ?: defValue
    @Synchronized override fun getFloat(key: String, defValue: Float) = (values[key] as? Number)?.toFloat() ?: defValue
    @Synchronized override fun getBoolean(key: String, defValue: Boolean) = values[key] as? Boolean ?: defValue
    @Synchronized override fun contains(key: String) = values.containsKey(key)
    override fun edit(): SharedPreferences.Editor = EditorImpl()

    private inner class EditorImpl : SharedPreferences.Editor {
        private val changes = LinkedHashMap<String, Any?>()
        private val removed = HashSet<String>()
        private var clear = false

        override fun putString(key: String, value: String?) = apply { changes[key] = value }
        override fun putStringSet(key: String, values: Set<String>?) = apply { changes[key] = values?.toSet() }
        override fun putInt(key: String, value: Int) = apply { changes[key] = value }
        override fun putLong(key: String, value: Long) = apply { changes[key] = value }
        override fun putFloat(key: String, value: Float) = apply { changes[key] = value }
        override fun putBoolean(key: String, value: Boolean) = apply { changes[key] = value }
        override fun remove(key: String) = apply { removed += key }
        override fun clear() = apply { clear = true }

        override fun commit(): Boolean {
            synchronized(this@FileSharedPreferences) {
                if (clear) values.clear()
                removed.forEach { values.remove(it) }
                changes.forEach { (k, v) -> if (v == null) values.remove(k) else values[k] = v }
                return save()
            }
        }

        override fun apply() {
            commit()
        }
    }
}

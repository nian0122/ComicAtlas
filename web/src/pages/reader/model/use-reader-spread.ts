import { computed, type Ref } from 'vue'
import {
  buildSpreads,
  effectiveReaderMode,
  leadingPageAt,
  spreadIndexForPage,
  spreadPageLabel,
  spreadStep,
  useReaderPageMeasures,
  type ReaderMode,
  type useReaderStore,
} from '@/features/reader-navigation'

type ReaderStore = ReturnType<typeof useReaderStore>

/** 跨页、页尺与页码：双页模式下进度按跨页领先页计算。 */
export function useReaderSpread(store: ReaderStore, mode: Ref<ReaderMode>, viewportWidth: Ref<number>) {
  const pageMeasures = useReaderPageMeasures()
  const spreads = computed(() => buildSpreads(store.pages, pageMeasures.get))
  const doubleMode = computed(() => effectiveReaderMode(mode.value, viewportWidth.value) === 'double')
  const currentSpread = computed(() => spreads.value[spreadIndexForPage(spreads.value, store.currentPage)])
  const rulerPage = computed(() =>
    doubleMode.value ? (currentSpread.value?.leading ?? store.currentPage) : store.currentPage,
  )
  function pageLabelFor(page: number) {
    return doubleMode.value ? spreadPageLabel(spreads.value, page) : String(page)
  }
  const pageLabel = computed(() => pageLabelFor(store.currentPage))
  const steps = computed(() =>
    doubleMode.value ? spreadStep(spreads.value, store.currentPage) : { next: 1, previous: 1 },
  )
  /** 页尺轨道按跨页定位：双页时位置单位是跨页，页码仍按整本章显示。 */
  const rulerPosition = computed(() =>
    doubleMode.value ? spreadIndexForPage(spreads.value, store.currentPage) + 1 : store.currentPage,
  )
  const rulerPositionTotal = computed(() => (doubleMode.value ? spreads.value.length : store.totalPages))
  function rulerPageForPosition(position: number) {
    return doubleMode.value ? leadingPageAt(spreads.value, position - 1) : position
  }
  /** 双页的进度按跨页领先页保存，页尺落到偶数页也不把尾页写进历史。 */
  function anchorPage() {
    if (effectiveReaderMode(mode.value, viewportWidth.value) !== 'double') return store.currentPage
    return leadingPageAt(spreads.value, spreadIndexForPage(spreads.value, store.currentPage))
  }

  return {
    pageMeasures,
    spreads,
    doubleMode,
    currentSpread,
    rulerPage,
    pageLabel,
    pageLabelFor,
    steps,
    rulerPosition,
    rulerPositionTotal,
    rulerPageForPosition,
    anchorPage,
  }
}

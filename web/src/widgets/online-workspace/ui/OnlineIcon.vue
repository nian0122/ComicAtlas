<script setup lang="ts">
import {
  AlertCircle,
  ArrowLeft,
  ArrowUpRight,
  Bookmark,
  BookOpen,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Download,
  Globe,
  Heart,
  Image,
  Layers,
  LayoutGrid,
  LibraryBig,
  MoreHorizontal,
  RotateCw,
  Search,
  SlidersHorizontal,
  Tag,
  X,
} from '@lucide/vue'

const icons = {
  heart: Heart,
  bookmark: Bookmark,
  image: Image,
  left: ChevronLeft,
  right: ChevronRight,
  down: ChevronDown,
  back: ArrowLeft,
  search: Search,
  check: Check,
  book: BookOpen,
  close: X,
  external: ArrowUpRight,
  layers: Layers,
  tag: Tag,
  success: CheckCircle2,
  warning: AlertCircle,
  globe: Globe,
  download: Download,
  more: MoreHorizontal,
  refresh: RotateCw,
  filter: SlidersHorizontal,
  grid: LayoutGrid,
  library: LibraryBig,
}

withDefaults(defineProps<{ name: keyof typeof icons; size?: number }>(), { size: 18 })
</script>

<template><component :is="icons[name]" :size="size" :stroke-width="1.6" aria-hidden="true" /></template>

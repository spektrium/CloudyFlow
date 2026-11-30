<template>
  <svg viewBox="0 0 24 24" class="cloudyflow h-8 w-8" aria-hidden="true">
    <path d="M12 2 22 12 12 22 2 12Z" />
  </svg>
</template>

<style scoped>
@reference '~/tailwind.css';

@keyframes pulse-mark {
  0% {
    transform: scale(1);
  }
  50% {
    transform: scale(0.86);
  }
  100% {
    transform: scale(1);
  }
}

.cloudyflow {
  animation: pulse-mark 1s ease infinite;
}

.cloudyflow :deep(path) {
  @apply fill-wp-text-100;
}
</style>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 200 200"
    :role="alt ? 'img' : 'presentation'"
    :aria-label="alt || undefined"
    :aria-hidden="alt ? undefined : true"
  >
    <circle cx="100" cy="100" r="78" fill="none" stroke="currentColor" stroke-width="8" />
    <g stroke="currentColor" stroke-width="10">
      <line x1="100" y1="22" x2="100" y2="58" />
      <line x1="100" y1="178" x2="100" y2="142" />
      <line x1="22" y1="100" x2="58" y2="100" />
      <line x1="178" y1="100" x2="142" y2="100" />
      <line x1="47" y1="47" x2="72" y2="72" />
      <line x1="153" y1="153" x2="128" y2="128" />
      <line x1="153" y1="47" x2="128" y2="72" />
      <line x1="47" y1="153" x2="72" y2="128" />
    </g>
    <circle cx="100" cy="100" r="26" fill="#DC2626" />
  </svg>
</template>

<script setup>
defineProps({
  alt: {
    type: String,
    default: ''
  }
})
</script>

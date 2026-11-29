<script setup lang="ts">
const props = defineProps<{ body: string }>();

type Block = { kind: 'heading' | 'text' | 'code'; text: string } | { kind: 'link'; text: string; url: string };

const blocks = computed(() => {
  const result: Block[] = [];
  let code: string[] | undefined;

  for (const raw of props.body.split(/\r?\n/)) {
    const line = raw.trim();
    if (line.startsWith('```')) {
      if (code) {
        result.push({ kind: 'code', text: code.join('\n') });
        code = undefined;
      } else {
        code = [];
      }
    } else if (code) {
      code.push(raw);
    } else if (/^#{1,6}\s+/.test(line)) {
      result.push({ kind: 'heading', text: line.replace(/^#{1,6}\s+/, '') });
    } else if (line) {
      const link = /^\[([^\]\n]+)\]\(([^()\s]+)\)$/.exec(line);
      const href = link?.[2];
      if (link?.[1] && href && isSafeCatalogLink(href)) {
        result.push({ kind: 'link', text: link[1], url: href });
      } else {
        result.push({ kind: 'text', text: line });
      }
    }
  }
  if (code?.length) {
    result.push({ kind: 'code', text: code.join('\n') });
  }
  return result;
});
</script>

<template>
  <div class="prose-content space-y-4">
    <template v-for="(block, index) in blocks" :key="index">
      <h2 v-if="block.kind === 'heading'" class="section-title mt-8">{{ block.text }}</h2>
      <pre v-else-if="block.kind === 'code'" dir="ltr"><code
        >{{ block.text }}</code
      ></pre>
      <a v-else-if="block.kind === 'link'" :href="block.url" class="inline-block underline" rel="noreferrer">
        {{ block.text }}
      </a>
      <p v-else class="leading-relaxed">{{ block.text }}</p>
    </template>
  </div>
</template>

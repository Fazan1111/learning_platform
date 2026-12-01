<script setup lang="ts">
const props = defineProps<{ body: string }>();

type HeadingBlock = { kind: 'heading'; level: 2 | 3; text: string };
type ListBlock = { kind: 'list'; ordered: boolean; items: string[] };
type Block =
  HeadingBlock | ListBlock | { kind: 'paragraph' | 'code'; text: string } | { kind: 'link'; text: string; url: string };

const blocks = computed(() => {
  const result: Block[] = [];
  let code: string[] | undefined;
  let paragraph: string[] = [];
  let list: ListBlock | undefined;

  const flushParagraph = () => {
    if (paragraph.length) {
      result.push({ kind: 'paragraph', text: paragraph.join(' ') });
      paragraph = [];
    }
  };
  const flushList = () => {
    if (list) {
      result.push(list);
      list = undefined;
    }
  };

  for (const raw of props.body.split(/\r?\n/)) {
    const line = raw.trim();

    if (line.startsWith('```')) {
      if (code) {
        result.push({ kind: 'code', text: code.join('\n') });
        code = undefined;
      } else {
        flushParagraph();
        flushList();
        code = [];
      }
      continue;
    }
    if (code) {
      code.push(raw);
      continue;
    }
    if (!line) {
      flushParagraph();
      flushList();
      continue;
    }

    const heading = /^(#{1,6})\s+(.+)$/.exec(line);
    if (heading?.[1] && heading[2]) {
      flushParagraph();
      flushList();
      result.push({ kind: 'heading', level: heading[1].length <= 2 ? 2 : 3, text: heading[2] });
      continue;
    }

    const unorderedItem = /^[-*]\s+(.+)$/.exec(line);
    const orderedItem = /^\d+[.)]\s+(.+)$/.exec(line);
    const itemText = unorderedItem?.[1] || orderedItem?.[1];
    if (itemText) {
      flushParagraph();
      const ordered = Boolean(orderedItem);
      if (list && list.ordered !== ordered) {
        flushList();
      }
      list ||= { kind: 'list', ordered, items: [] };
      list.items.push(itemText);
      continue;
    }

    const link = /^\[([^\]\n]+)\]\(([^()\s]+)\)$/.exec(line);
    const href = link?.[2];
    if (link?.[1] && href && isSafeCatalogLink(href)) {
      flushParagraph();
      flushList();
      result.push({ kind: 'link', text: link[1], url: href });
      continue;
    }

    if (list?.items.length) {
      const lastIndex = list.items.length - 1;
      list.items[lastIndex] = `${list.items[lastIndex]} ${line}`;
    } else {
      paragraph.push(line);
    }
  }

  if (code) {
    result.push({ kind: 'code', text: code.join('\n') });
  }
  flushParagraph();
  flushList();
  return result;
});
</script>

<template>
  <div class="prose-content">
    <template v-for="(block, index) in blocks" :key="index">
      <h2 v-if="block.kind === 'heading' && block.level === 2" class="lesson-section-title">
        {{ block.text }}
      </h2>
      <h3 v-else-if="block.kind === 'heading'" class="lesson-subsection-title">{{ block.text }}</h3>
      <ol v-else-if="block.kind === 'list' && block.ordered" class="lesson-list lesson-list-ordered">
        <li v-for="(item, itemIndex) in block.items" :key="itemIndex">{{ item }}</li>
      </ol>
      <ul v-else-if="block.kind === 'list'" class="lesson-list">
        <li v-for="(item, itemIndex) in block.items" :key="itemIndex">{{ item }}</li>
      </ul>
      <pre v-else-if="block.kind === 'code'" dir="ltr"><code>{{ block.text }}</code></pre>
      <a v-else-if="block.kind === 'link'" :href="block.url" class="lesson-resource-link" rel="noreferrer">
        <span>{{ block.text }}</span>
        <span aria-hidden="true">↗</span>
      </a>
      <p v-else>{{ block.text }}</p>
    </template>
  </div>
</template>

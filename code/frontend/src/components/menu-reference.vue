<template>
    <section v-if="items.length || history.length" class="reference card">
        <div v-if="history.length" class="archive">
            <strong>校园味道 · 2021 年报道</strong>
            <p>{{ history.join('、') }}</p>
            <a href="https://news.fzu.edu.cn/info/1031/18406.htm" target="_blank" rel="noopener noreferrer">福州大学新闻网 · 查看原文 ↗</a>
            <p class="muted">历史记录，当前是否供应请以窗口为准。</p>
        </div>
        <details v-if="items.length">
            <summary>参考菜单 · {{ items.length }} 项 <span class="chip">模拟数据</span></summary>
            <p class="muted">按品类整理的演示样例，非门店报价，不参与评分与推荐。</p>
            <ul>
                <li v-for="item in items" :key="item.station + '/' + item.name">
                    <span>{{ item.name }}</span>
                    <span class="score-num">约 ¥{{ item.estimate }}/{{ item.unit }}</span>
                </li>
            </ul>
        </details>
    </section>
</template>

<script setup>
import { computed } from 'vue';
import menu from '../utils/menu-reference.json';

const props = defineProps({
    place: { type: String, required: true },
    station: { type: String, default: '' },
});

const archive = {
    玫瑰园食惠餐厅: ['咖喱饭', '手工骨汤水饺'],
    桃李园餐厅: ['福大肉包', '东坡肉'],
    海棠园京元餐厅: ['瓦香鸡块', '酱油黄豆猪脚'],
    丹桂园朝阳餐厅: ['担担面', '渔家傲金汤', '小碗菜鸡蛋肉泥汤', '烤盘饭', '黑椒鸡排饭'],
    紫荆园捷祥餐厅: ['漳州鸭面', '粉蒸肉'],
};

const history = computed(() => props.station ? [] : archive[props.place] || []);
const items = computed(() => (menu[props.place] || []).filter((item) => !props.station || item.station === props.station));
</script>

<style scoped>
.reference { padding: var(--sp-3) var(--sp-4); margin-top: var(--sp-3); font-size: var(--text-sm); }
.archive + details { margin-top: var(--sp-2); border-top: 1px solid var(--line); }
.reference p { margin: var(--sp-2) 0; line-height: var(--leading-sm); }
.reference a { color: var(--brand-dark); }
.reference summary { cursor: pointer; min-height: var(--control-height-md); line-height: var(--control-height-md); font-weight: 600; }
.reference ul { margin: 0; padding: 0; }
.reference li { display: flex; justify-content: space-between; gap: var(--sp-2); padding: var(--sp-2) 0; border-top: 1px solid var(--line); }
.reference .score-num { white-space: nowrap; color: var(--ink-3); }
</style>

<script setup lang="ts">
import * as echarts from "echarts/core";
import { LineChart } from "echarts/charts";
import { GridComponent, TooltipComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import type { PriceSeries } from "../api/market";

echarts.use([LineChart, GridComponent, TooltipComponent, CanvasRenderer]);

const props = defineProps<{
  series: PriceSeries | null;
  changePercent: number;
}>();

const chartElement = ref<HTMLDivElement | null>(null);
let chart: echarts.ECharts | undefined;
let resizeObserver: ResizeObserver | undefined;

function renderChart() {
  if (!chart || !props.series) return;

  const positive = props.changePercent >= 0;
  const accent = positive ? "#17845b" : "#d44f43";
  chart.setOption(
    {
      animationDuration: 420,
      grid: { left: 8, right: 8, top: 16, bottom: 24, containLabel: true },
      tooltip: {
        trigger: "axis",
        backgroundColor: "#202a27",
        borderWidth: 0,
        textStyle: {
          color: "#f4f6f4",
          fontFamily: "Manrope, sans-serif",
          fontSize: 11,
        },
        formatter: (items: unknown) => {
          const point = Array.isArray(items)
            ? (items[0] as { axisValueLabel?: string; value?: number })
            : undefined;
          return `${point?.axisValueLabel ?? ""}<br/><strong>¥${Number(point?.value ?? 0).toFixed(2)}</strong>`;
        },
      },
      xAxis: {
        type: "category",
        boundaryGap: false,
        data: props.series.points.map((point) => point.time),
        axisLine: { lineStyle: { color: "#e0e6e2" } },
        axisTick: { show: false },
        axisLabel: { color: "#87928d", fontSize: 10, margin: 12 },
      },
      yAxis: {
        type: "value",
        scale: true,
        splitNumber: 3,
        axisLabel: {
          color: "#87928d",
          fontSize: 10,
          formatter: (value: number) => value.toFixed(0),
        },
        splitLine: { lineStyle: { color: "#edf0ee", type: "dashed" } },
      },
      series: [
        {
          type: "line",
          data: props.series.points.map((point) => point.price),
          smooth: 0.32,
          symbol: "none",
          lineStyle: { color: accent, width: 2.5 },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: `${accent}28` },
              { offset: 1, color: `${accent}00` },
            ]),
          },
        },
      ],
    },
    true,
  );
}

onMounted(() => {
  if (!chartElement.value) return;
  chart = echarts.init(chartElement.value, undefined, { renderer: "canvas" });
  resizeObserver = new ResizeObserver(() => chart?.resize());
  resizeObserver.observe(chartElement.value);
  renderChart();
});

watch(() => [props.series, props.changePercent], renderChart, { deep: true });

onBeforeUnmount(() => {
  resizeObserver?.disconnect();
  chart?.dispose();
});
</script>

<template>
  <div
    ref="chartElement"
    class="trend-chart"
    role="img"
    :aria-label="`${series?.period ?? ''} 演示价格走势`"
  />
</template>

<style scoped>
.trend-chart {
  width: 100%;
  height: 188px;
}
</style>

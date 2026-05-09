<template>
  <div>
    <h2>监控面板</h2>
    <p>服务状态: 运行中</p>
    <p>任务总数: {{ stats.totalTasks }}</p>
    <p>成功率: {{ stats.successRate }}%</p>
  </div>
</template>

<script>
export default {
  data() {
    return {
      stats: {
        totalTasks: 0,
        successRate: 0
      }
    }
  },
  mounted() {
    // Mock data, in real app fetch from API
    this.stats = { totalTasks: 10, successRate: 95 }
  }
}
</script>
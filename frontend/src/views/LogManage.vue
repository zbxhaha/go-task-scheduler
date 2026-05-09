<template>
  <el-table :data="logs" style="width: 100%">
    <el-table-column prop="task_id" label="任务ID"></el-table-column>
    <el-table-column prop="status" label="状态"></el-table-column>
    <el-table-column prop="duration" label="耗时(ms)"></el-table-column>
    <el-table-column prop="executed_at" label="执行时间"></el-table-column>
    <el-table-column prop="message" label="消息"></el-table-column>
  </el-table>
</template>

<script>
import axios from 'axios'

export default {
  data() {
    return { logs: [] }
  },
  mounted() {
    this.fetchLogs()
  },
  methods: {
    async fetchLogs() {
      const res = await axios.get('/logs')
      this.logs = res.data
    }
  }
}
</script>
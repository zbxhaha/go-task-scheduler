<template>
  <el-table :data="nodes" style="width: 100%">
    <el-table-column prop="name" label="节点名称"></el-table-column>
    <el-table-column prop="address" label="地址"></el-table-column>
    <el-table-column prop="status" label="状态"></el-table-column>
    <el-table-column prop="last_seen" label="最后在线"></el-table-column>
  </el-table>
</template>

<script>
import axios from 'axios'

export default {
  data() {
    return { nodes: [] }
  },
  mounted() {
    this.fetchNodes()
  },
  methods: {
    async fetchNodes() {
      const res = await axios.get('/nodes')
      this.nodes = res.data
    }
  }
}
</script>
<template>
  <div>
    <el-button type="primary" @click="showCreateDialog = true">创建任务</el-button>
    <el-table :data="tasks" style="width: 100%">
      <el-table-column prop="name" label="任务名称" width="180"></el-table-column>
      <el-table-column prop="cron_expr" label="Cron 表达式" width="180"></el-table-column>
      <el-table-column prop="command" label="命令"></el-table-column>
      <el-table-column prop="status" label="状态" width="100"></el-table-column>
      <el-table-column label="操作" width="150">
        <template #default="scope">
          <el-button size="mini" type="danger" @click="deleteTask(scope.row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="showCreateDialog" title="创建任务">
      <el-form :model="newTask" label-width="120px">
        <el-form-item label="任务名称">
          <el-input v-model="newTask.name"></el-input>
        </el-form-item>
        <el-form-item label="Cron 表达式">
          <el-input v-model="newTask.cron_expr"></el-input>
        </el-form-item>
        <el-form-item label="命令">
          <el-input v-model="newTask.command"></el-input>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="showCreateDialog = false">取消</el-button>
          <el-button type="primary" @click="createTask">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'TaskList',
  data() {
    return {
      tasks: [],
      showCreateDialog: false,
      newTask: {
        name: '',
        cron_expr: '',
        command: ''
      }
    }
  },
  mounted() {
    this.fetchTasks()
  },
  methods: {
    async fetchTasks() {
      const response = await axios.get('/api/tasks')
      this.tasks = response.data
    },
    async createTask() {
      await axios.post('/api/tasks', this.newTask)
      this.showCreateDialog = false
      this.newTask = { name: '', cron_expr: '', command: '' }
      this.fetchTasks()
    },
    async deleteTask(id) {
      await axios.delete(`/api/tasks/${id}`)
      this.fetchTasks()
    }
  }
}
</script>
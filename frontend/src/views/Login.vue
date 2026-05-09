<template>
  <el-form :model="form" @submit.prevent="login">
    <el-form-item label="用户名">
      <el-input v-model="form.username"></el-input>
    </el-form-item>
    <el-form-item label="密码">
      <el-input v-model="form.password" type="password"></el-input>
    </el-form-item>
    <el-button type="primary" native-type="submit">登录</el-button>
  </el-form>
</template>

<script>
import axios from 'axios'

export default {
  data() {
    return {
      form: { username: '', password: '' }
    }
  },
  methods: {
    async login() {
      try {
        const res = await axios.post('/login', this.form)
        localStorage.setItem('token', res.data.token)
        this.$router.push('/tasks')
      } catch (err) {
        this.$message.error('登录失败')
      }
    }
  }
}
</script>
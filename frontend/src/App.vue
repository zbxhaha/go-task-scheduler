<template>
  <div id="app">
    <el-container style="height: 100vh">
      <el-header>
        <h1>分布式定时任务调度平台</h1>
        <el-button @click="logout" style="float: right" v-if="$route.path !== '/login'">登出</el-button>
      </el-header>
      <el-container>
        <el-aside width="200px" v-if="$route.path !== '/login'">
          <el-menu :default-active="$route.path" router>
            <el-menu-item index="/tasks">任务管理</el-menu-item>
            <el-menu-item index="/logs">日志管理</el-menu-item>
            <el-menu-item index="/nodes">节点管理</el-menu-item>
            <el-menu-item index="/dashboard">监控面板</el-menu-item>
          </el-menu>
        </el-aside>
        <el-main>
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script>
export default {
  methods: {
    logout() {
      localStorage.removeItem('token')
      this.$router.push('/login')
    }
  }
}
</script>

<style>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}
</style>
<script setup lang="ts">
import { reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';
import { useAuthStore } from '@/stores/auth';
import type { LoginParams } from '@/types';

const router = useRouter();
const route = useRoute();
const authStore = useAuthStore();

const formRef = ref<FormInstance>();
const loading = ref(false);

const form = reactive<LoginParams>({
  email: '',
  password: '',
});

const rules: FormRules<LoginParams> = {
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '邮箱格式不正确', trigger: ['blur', 'change'] },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少 6 位', trigger: 'blur' },
  ],
};

async function onSubmit() {
  if (loading.value) return;

  const valid = await formRef.value?.validate().catch(() => false);
  if (!valid) return;

  loading.value = true;
  try {
    await authStore.login({ email: form.email, password: form.password });
    ElMessage.success('登录成功');
    // 防开放重定向
    const raw = (route.query.redirect as string) || '/dashboard';
    const redirect =
      raw.startsWith('/') && !raw.startsWith('//') && !raw.startsWith('/login')
        ? raw
        : '/dashboard';

    // 防重定向到登录页自身
    router.replace(redirect);
  } catch {
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <div class="brand">
        <h1>Au3tech</h1>
        <p>后台管理系统</p>
      </div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        size="large"
        label-position="top"
        @submit.prevent="onSubmit"
      >
        <el-form-item label="邮箱" prop="email">
          <el-input
            v-model="form.email"
            placeholder="请输入邮箱"
            prefix-icon="Message"
            autocomplete="username"
            clearable
          />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
            prefix-icon="Lock"
            autocomplete="current-password"
            show-password
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" class="submit-btn" :loading="loading" native-type="submit">
            登 录
          </el-button>
        </el-form-item>
      </el-form>

      <el-alert title="仅限管理员账号登录" type="info" :closable="false" show-icon class="tip" />
    </div>
  </div>
</template>

<style scoped lang="less">
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--login-gradient);
  transition: background 0.3s;

  .login-card {
    width: 400px;
    padding: @spacing-xl 36px 28px;
    background: var(--color-bg-container);
    border-radius: @border-radius-base;
    box-shadow: var(--shadow-lg);
    transition:
      background-color 0.3s,
      box-shadow 0.3s;

    .brand {
      text-align: center;
      margin-bottom: 28px;

      h1 {
        margin: 0;
        font-size: @font-size-xxl;
        color: var(--color-text-primary);
      }

      p {
        margin: 6px 0 0;
        font-size: @font-size-sm;
        color: var(--color-text-secondary);
      }
    }

    .submit-btn {
      width: 100%;
    }

    .tip {
      margin-top: @spacing-sm;
    }
  }
}
</style>

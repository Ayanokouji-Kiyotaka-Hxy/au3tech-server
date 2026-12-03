<script setup lang="ts">
import { computed, reactive, ref, useTemplateRef } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Download, Edit, Key, MoreFilled, Plus } from '@element-plus/icons-vue';
import type { FormInstance, FormRules } from 'element-plus';
import { BatchActionBar, DictTag, FormDialog, ListExport, ProTable } from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import type { ProTableColumn, SearchField } from '@/components/ProTable/types';
import * as usersApi from '@/api/users';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import { useAuthStore } from '@/stores/auth';
import type {
  AdminUser,
  CreateUserPayload,
  ResetPasswordPayload,
  UpdateUserPayload,
} from '@/types';
import { formatTime } from '@/utils/tools';
import { getDictLabel } from '@/constants/dict';
import type { ExportColumn } from '@/utils/export';

const authStore = useAuthStore();
const currentUserId = computed(() => authStore.user?.id);

// ! ----- ProTable -----
const proTableRef = useTemplateRef('proTableRef');
const listExportRef = useTemplateRef('listExportRef');

const columns: ProTableColumn<AdminUser>[] = [
  // { type: 'index', label: '#', width: 60, align: 'center' },
  { prop: 'id', label: 'ID', width: 70, align: 'center', sortable: 'custom' },
  { prop: 'name', label: '姓名', minWidth: 140, showOverflowTooltip: true, sortable: 'custom' },
  { prop: 'email', label: '邮箱', minWidth: 200, showOverflowTooltip: true, sortable: 'custom' },
  { prop: 'role', label: '角色', width: 110, align: 'center', slot: 'role', sortable: 'custom' },
  {
    prop: 'createdAt',
    label: '创建时间',
    width: 150,
    formatter: (r) => formatTime(r.createdAt),
    sortable: 'custom',
  },
  {
    prop: 'updatedAt',
    label: '更新时间',
    width: 150,
    formatter: (r) => formatTime(r.updatedAt),
    sortable: 'custom',
  },
  { label: '操作', width: 200, fixed: 'right', align: 'center', slot: 'actions' },
];

const exportColumns: ExportColumn<AdminUser>[] = [
  { key: 'id', title: 'ID' },
  { key: 'name', title: '姓名' },
  { key: 'email', title: '邮箱' },
  { key: 'role', title: '角色', value: (row) => getDictLabel('role', row.role, row.role) },
  { key: 'createdAt', title: '创建时间', value: (row) => formatTime(row.createdAt) },
];

const searchFields: SearchField[] = [
  { prop: 'keyword', label: '关键词', type: 'input', placeholder: '姓名或邮箱', width: 300 },
];

// ! ----- 创建 / 编辑弹窗 -----
const dialogRef = useTemplateRef('dialogRef');
const dialogMode = ref<'create' | 'edit'>('create');

const createFields: FormField[] = [
  {
    prop: 'name',
    label: '姓名',
    span: 12,
    rules: [
      { required: true, message: '请输入姓名', trigger: 'blur' },
      { max: 50, message: '不超过 50 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'email',
    label: '邮箱',
    span: 12,
    rules: [
      { required: true, message: '请输入邮箱', trigger: 'blur' },
      { type: 'email', message: '邮箱格式不正确', trigger: 'blur' },
    ],
  },
  {
    prop: 'password',
    label: '初始密码',
    type: 'slot',
    slot: 'field-password',
    span: 12,
    rules: [
      { required: true, message: '请输入初始密码', trigger: 'blur' },
      { min: 6, message: '至少 6 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'role',
    label: '角色',
    type: 'select',
    dictType: 'role',
    span: 12,
    defaultValue: 'user',
    rules: [{ required: true, message: '请选择角色', trigger: 'change' }],
  },
];

const editFields: FormField[] = [
  { prop: 'email', label: '邮箱', type: 'slot', slot: 'field-email-readonly' },
  {
    prop: 'name',
    label: '姓名',
    span: 12,
    rules: [
      { required: true, message: '请输入姓名', trigger: 'blur' },
      { max: 50, message: '不超过 50 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'role',
    label: '角色',
    type: 'select',
    dictType: 'role',
    span: 12,
    rules: [{ required: true, message: '请选择角色', trigger: 'change' }],
  },
];

const activeFields = computed(() => (dialogMode.value === 'create' ? createFields : editFields));

async function onSubmit(data: AdminUser, ctx: { mode: 'create' | 'edit'; original?: AdminUser }) {
  if (ctx.mode === 'create') {
    const payload: CreateUserPayload = {
      name: data.name,
      email: data.email,
      password: data.password!,
      role: data.role,
    };
    await usersApi.createUser(payload);
  } else if (ctx.original) {
    // email 不可改，只提交 name/role
    const payload: UpdateUserPayload = {
      name: data.name,
      email: data.email,
      role: data.role,
    };
    await usersApi.updateUser(ctx.original.id, payload);
  }
  await proTableRef.value?.refresh();
}

function openCreate() {
  dialogMode.value = 'create';
  dialogRef.value?.open('create');
}

function openEdit(row: AdminUser) {
  dialogMode.value = 'edit';
  dialogRef.value?.open('edit', row);
}

const onRowAction = (command: string, row: AdminUser) => {
  if (command === 'reset') openResetPassword(row);
  else if (command === 'delete') void onDeleteUser(row);
};

// 重置密码
const pwdVisible = ref(false);
const pwdSaving = ref(false);
const pwdTarget = ref<AdminUser | null>(null);
const pwdFormRef = ref<FormInstance>();
const pwdForm = reactive({ password: '', confirmPassword: '' });

const pwdRules: FormRules = {
  password: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '至少 6 个字符', trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_rule, value: string, callback) => {
        if (value !== pwdForm.password) callback(new Error('两次输入不一致'));
        else callback();
      },
      trigger: 'blur',
    },
  ],
};

function openResetPassword(row: AdminUser) {
  pwdTarget.value = row;
  pwdForm.password = '';
  pwdForm.confirmPassword = '';
  pwdVisible.value = true;
  pwdFormRef.value?.clearValidate();
}

async function submitResetPassword() {
  if (!pwdFormRef.value || !pwdTarget.value) return;
  const valid = await pwdFormRef.value.validate().catch(() => false);
  if (!valid) return;
  pwdSaving.value = true;
  try {
    const payload: ResetPasswordPayload = { password: pwdForm.password };
    await usersApi.resetUserPassword(pwdTarget.value.id, payload);
    ElMessage.success('密码已重置');
    pwdVisible.value = false;
  } finally {
    pwdSaving.value = false;
  }
}

// ! ----- 删除 -----
const onDeleteUser = async (row: AdminUser) => {
  try {
    await ElMessageBox.confirm(`确认删除用户 [${row.name}] ?`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }

  proTableRef.value?.setRowLoading(row.id, true);
  try {
    await usersApi.deleteUser(row.id);
    ElMessage.success('删除成功');
  } finally {
    proTableRef.value?.setRowLoading(row.id, false);
  }
  await proTableRef.value?.refresh();
};

// ! ----- 批量删除 -----
//#region
const batchDeleting = ref(false);
const batchDeleteFailures = ref<BatchFailure<AdminUser>[]>([]);

const executeBatchDelete = async (items: AdminUser[], skipped: BatchFailure<AdminUser>[] = []) => {
  const result = await runBatch(
    items,
    (row) => usersApi.deleteUser(row.id, { slient: true }),
    (row) => row.name || `#${row.id}`,
  );
  const failures = [...result.failed, ...skipped];

  batchDeleteFailures.value = failures;
  proTableRef.value?.clearSelection();
  await proTableRef.value?.refresh();
  await showBatchResult(
    '删除',
    { succeeded: result.succeeded, failed: failures },
    '用户',
    failures.length > 0 ? retryBatchDelete : undefined,
  );
};

const retryBatchDelete = async () => {
  const items = batchDeleteFailures.value.flatMap((failure) =>
    failure.item ? [failure.item] : [],
  );
  if (items.length === 0) return;
  await executeBatchDelete(items);
};

const onBatchDeleteUsers = async (selected: AdminUser[]) => {
  if (selected.length === 0 || batchDeleting.value) return;

  const targets = selected.filter((row) => row.id !== currentUserId.value);
  const skipped: BatchFailure<AdminUser>[] = selected
    .filter((row) => row.id === currentUserId.value)
    .map((row) => ({ label: row.name || `#${row.id}`, reason: '不能删除当前登录用户' }));

  if (targets.length === 0) {
    ElMessage.warning('不能删除当前登录用户');
    return;
  }
  if (!checkBatchLimit('删除', targets.length, '用户')) return;

  try {
    const extra = skipped.length > 0 ? `，将跳过 ${skipped.length} 个当前用户` : '';
    await ElMessageBox.confirm(
      `确认删除选中的 ${targets.length} 个用户${extra}？此操作不可撤销。`,
      '批量删除确认',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
    );
  } catch {
    return;
  }

  batchDeleting.value = true;
  try {
    await executeBatchDelete(targets, skipped);
  } finally {
    batchDeleting.value = false;
  }
};
//#endregion
</script>

<template>
  <div class="users-page">
    <ProTable
      ref="proTableRef"
      :columns="columns"
      :request="usersApi.listUsers"
      :search-fields="searchFields"
      :selectable="true"
      :cross-page-selection="true"
      :sync-url="true"
      show-filter-chips
    >
      <!-- 空态操作 -->
      <template #empty-actions="{ type }">
        <el-button v-if="type === 'empty'" type="primary" :icon="Plus" @click="openCreate">
          新建用户
        </el-button>
      </template>

      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreate">新建用户</el-button>
      </template>

      <template #toolbar-extra>
        <ListExport
          ref="listExportRef"
          entity="用户"
          storage-key="users.list.export"
          :columns="exportColumns"
          :get-current-rows="() => proTableRef?.getCurrentRows() ?? []"
          :get-selected-rows="() => proTableRef?.getSelectionInListOrder() ?? []"
          :disabled="batchDeleting"
        />
      </template>

      <!-- 批量操作栏 -->
      <template #selection-bar="{ count, selected, clear, selectAllLoading }">
        <BatchActionBar :count="count" :loading="batchDeleting" @clear="clear">
          <el-button
            text
            type="primary"
            :icon="Download"
            :disabled="batchDeleting || selectAllLoading"
            @click="listExportRef?.openSelected()"
          >
            导出选中
          </el-button>
          <el-button
            text
            type="danger"
            :icon="Delete"
            :loading="batchDeleting"
            @click="onBatchDeleteUsers(selected)"
          >
            批量删除
          </el-button>
        </BatchActionBar>
      </template>

      <template #col-role="{ row }">
        <DictTag type="role" :value="row.role" />
      </template>

      <template #col-actions="{ row }">
        <el-button text type="warning" :icon="Edit" @click="openEdit(row)">编辑</el-button>
        <el-dropdown trigger="click" @command="onRowAction($event, row)">
          <el-button text type="info" :icon="MoreFilled">更多</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="reset" :icon="Key">重置密码</el-dropdown-item>
              <el-dropdown-item
                command="delete"
                divided
                :icon="Delete"
                :disabled="row.id === currentUserId"
                class="dropdown-item--danger"
              >
                删除
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </template>
    </ProTable>

    <!-- 创建 / 编辑 -->
    <FormDialog ref="dialogRef" title="用户" :fields="activeFields" :submit-handler="onSubmit">
      <template #field-password="{ model }">
        <el-input
          v-model="model.password"
          type="password"
          show-password
          placeholder="至少 6 个字符"
          maxlength="64"
        />
      </template>
      <template #field-email-readonly="{ model }">
        <el-input :model-value="model.email" disabled />
      </template>
    </FormDialog>

    <!-- 重置密码 -->
    <el-dialog v-model="pwdVisible" title="重置密码" width="420px" :close-on-click-modal="false">
      <el-form ref="pwdFormRef" :model="pwdForm" :rules="pwdRules" label-width="90px">
        <el-form-item label="用户">
          <span class="pwd-user">{{ pwdTarget?.name }}（{{ pwdTarget?.email }}）</span>
        </el-form-item>
        <el-form-item label="新密码" prop="password">
          <el-input
            v-model="pwdForm.password"
            type="password"
            show-password
            maxlength="64"
            placeholder="至少 6 个字符"
          />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input
            v-model="pwdForm.confirmPassword"
            type="password"
            show-password
            maxlength="64"
            placeholder="再次输入新密码"
            @keyup.enter="submitResetPassword"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button :disabled="pwdSaving" @click="pwdVisible = false">取消</el-button>
        <el-button type="primary" :loading="pwdSaving" @click="submitResetPassword">
          确认重置
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped lang="less">
.users-page {
  // 撑满内容区：表格占满剩余高度，超出部分在表格内部滚动
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-height: 0;

  .pwd-user {
    color: var(--color-text-regular);
    font-size: @font-size-sm;
  }
}
</style>

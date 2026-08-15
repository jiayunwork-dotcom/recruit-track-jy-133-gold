import { useState, useEffect } from 'react';
import { Table, Select, Modal, Form, Input, Tag, Space, message, Popconfirm, Button } from 'antd';
import { EditOutlined, KeyOutlined } from '@ant-design/icons';
import AppLayout from '../components/Layout';
import { authApi } from '../lib/api';

const { Option } = Select;

const roleMap = {
  hr: { color: 'blue', text: 'HR' },
  interviewer: { color: 'green', text: '面试官' },
  manager: { color: 'orange', text: '部门负责人' },
};

export default function UsersPage() {
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(false);
  const [roleFilter, setRoleFilter] = useState('');
  const [editModalVisible, setEditModalVisible] = useState(false);
  const [editingUser, setEditingUser] = useState(null);
  const [form] = Form.useForm();

  const fetchUsers = async () => {
    setLoading(true);
    try {
      const params = {};
      if (roleFilter) params.role = roleFilter;
      const res = await authApi.getUsers(params);
      setUsers(res.data || []);
    } catch (err) {
      message.error('获取用户列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchUsers();
  }, [roleFilter]);

  const handleEdit = (record) => {
    setEditingUser(record);
    form.setFieldsValue({
      name: record.name,
      role: record.role,
      department: record.department,
    });
    setEditModalVisible(true);
  };

  const handleEditSubmit = async () => {
    try {
      const values = await form.validateFields();
      await authApi.updateUser(editingUser.id, values);
      message.success('用户信息更新成功');
      setEditModalVisible(false);
      fetchUsers();
    } catch (err) {
      if (err.message) {
        message.error(err.message);
      }
    }
  };

  const handleResetPassword = async (id) => {
    try {
      await authApi.resetPassword(id);
      message.success('密码已重置为 reset123');
    } catch (err) {
      message.error(err.message || '重置密码失败');
    }
  };

  const columns = [
    { title: '用户名', dataIndex: 'username', key: 'username' },
    { title: '姓名', dataIndex: 'name', key: 'name' },
    {
      title: '角色',
      dataIndex: 'role',
      key: 'role',
      render: (val) => {
        const info = roleMap[val] || { color: 'default', text: val };
        return <Tag color={info.color}>{info.text}</Tag>;
      },
    },
    { title: '部门', dataIndex: 'department', key: 'department' },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      render: (val) => val ? new Date(val).toLocaleString('zh-CN') : '-',
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space size="small">
          <Button size="small" type="link" icon={<EditOutlined />} onClick={() => handleEdit(record)}>编辑</Button>
          <Popconfirm
            title="确定重置该用户密码为 reset123?"
            onConfirm={() => handleResetPassword(record.id)}
          >
            <Button size="small" type="link" icon={<KeyOutlined />}>重置密码</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <AppLayout>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h2 style={{ margin: 0 }}>用户管理</h2>
        <Space>
          <span>按角色筛选:</span>
          <Select
            style={{ width: 150 }}
            placeholder="全部角色"
            allowClear
            value={roleFilter || undefined}
            onChange={(val) => setRoleFilter(val || '')}
          >
            <Option value="hr">HR</Option>
            <Option value="interviewer">面试官</Option>
            <Option value="manager">部门负责人</Option>
          </Select>
        </Space>
      </div>

      <Table
        columns={columns}
        dataSource={users}
        rowKey="id"
        loading={loading}
        pagination={{ pageSize: 10 }}
      />

      <Modal
        title="编辑用户"
        open={editModalVisible}
        onOk={handleEditSubmit}
        onCancel={() => setEditModalVisible(false)}
        destroyOnClose
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="姓名" rules={[{ required: true, message: '请输入姓名' }]}>
            <Input placeholder="请输入姓名" />
          </Form.Item>
          <Form.Item name="role" label="角色" rules={[{ required: true, message: '请选择角色' }]}>
            <Select placeholder="请选择角色">
              <Option value="hr">HR</Option>
              <Option value="interviewer">面试官</Option>
              <Option value="manager">部门负责人</Option>
            </Select>
          </Form.Item>
          <Form.Item name="department" label="部门">
            <Input placeholder="请输入部门" />
          </Form.Item>
        </Form>
      </Modal>
    </AppLayout>
  );
}

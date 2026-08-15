import { useState, useEffect } from 'react';
import { Table, Button, Modal, Form, Input, InputNumber, Select, Tag, Space, message, Popconfirm } from 'antd';
import { PlusOutlined, CopyOutlined, DeleteOutlined } from '@ant-design/icons';
import AppLayout from '../components/Layout';
import { positionApi } from '../lib/api';

const { TextArea } = Input;
const { Option } = Select;

const statusMap = {
  draft: { color: 'default', text: '草稿' },
  recruiting: { color: 'processing', text: '招聘中' },
  paused: { color: 'warning', text: '已暂停' },
  closed: { color: 'error', text: '已关闭' },
};

const urgencyMap = {
  normal: { color: 'default', text: '普通' },
  urgent: { color: 'warning', text: '紧急' },
  critical: { color: 'error', text: '极紧急' },
};

export default function PositionsPage() {
  const [positions, setPositions] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingPosition, setEditingPosition] = useState(null);
  const [form] = Form.useForm();

  const fetchPositions = async () => {
    setLoading(true);
    try {
      const res = await positionApi.list();
      setPositions(res.data || []);
    } catch (err) {
      message.error('获取职位列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchPositions();
  }, []);

  const handleCreate = () => {
    setEditingPosition(null);
    form.resetFields();
    form.setFieldsValue({
      headcount: 1,
      urgency: 'normal',
    });
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingPosition(record);
    form.setFieldsValue({
      name: record.name,
      department: record.department,
      location: record.location,
      salaryMin: record.salaryMin,
      salaryMax: record.salaryMax,
      description: record.description,
      headcount: record.headcount,
      urgency: record.urgency,
    });
    setModalVisible(true);
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      if (editingPosition) {
        await positionApi.update(editingPosition.id, values);
        message.success('更新成功');
      } else {
        await positionApi.create(values);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchPositions();
    } catch (err) {
      if (err.message) {
        message.error(err.message);
      }
    }
  };

  const handleStatusChange = async (id, status) => {
    try {
      await positionApi.updateStatus(id, status);
      message.success('状态更新成功');
      fetchPositions();
    } catch (err) {
      message.error(err.message || '状态更新失败');
    }
  };

  const handleCopy = async (id) => {
    try {
      await positionApi.copy(id);
      message.success('复制成功');
      fetchPositions();
    } catch (err) {
      message.error('复制失败');
    }
  };

  const handleDelete = async (id) => {
    try {
      await positionApi.delete(id);
      message.success('删除成功');
      fetchPositions();
    } catch (err) {
      message.error('删除失败');
    }
  };

  const columns = [
    { title: '职位名称', dataIndex: 'name', key: 'name' },
    { title: '所属部门', dataIndex: 'department', key: 'department' },
    { title: '工作地点', dataIndex: 'location', key: 'location' },
    {
      title: '薪资范围',
      key: 'salary',
      render: (_, record) => `${record.salaryMin || 0}K - ${record.salaryMax || 0}K`,
    },
    { title: '招聘人数', dataIndex: 'headcount', key: 'headcount' },
    {
      title: '紧急程度',
      dataIndex: 'urgency',
      key: 'urgency',
      render: (val) => {
        const info = urgencyMap[val] || { color: 'default', text: val };
        return <Tag color={info.color}>{info.text}</Tag>;
      },
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (val) => {
        const info = statusMap[val] || { color: 'default', text: val };
        return <Tag color={info.color}>{info.text}</Tag>;
      },
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space size="small">
          {record.status === 'draft' && (
            <>
              <Button size="small" type="link" onClick={() => handleEdit(record)}>编辑</Button>
              <Button size="small" type="link" onClick={() => handleStatusChange(record.id, 'recruiting')}>发布</Button>
            </>
          )}
          {record.status === 'recruiting' && (
            <>
              <Button size="small" type="link" onClick={() => handleStatusChange(record.id, 'paused')}>暂停</Button>
              <Button size="small" type="link" onClick={() => handleStatusChange(record.id, 'closed')}>关闭</Button>
            </>
          )}
          {record.status === 'paused' && (
            <>
              <Button size="small" type="link" onClick={() => handleStatusChange(record.id, 'recruiting')}>恢复</Button>
              <Button size="small" type="link" onClick={() => handleStatusChange(record.id, 'closed')}>关闭</Button>
            </>
          )}
          {record.status === 'closed' && (
            <Button size="small" type="link" icon={<CopyOutlined />} onClick={() => handleCopy(record.id)}>复制</Button>
          )}
          <Popconfirm title="确定删除?" onConfirm={() => handleDelete(record.id)}>
            <Button size="small" type="link" danger icon={<DeleteOutlined />}>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <AppLayout>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between' }}>
        <h2 style={{ margin: 0 }}>职位管理</h2>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>新建职位</Button>
      </div>

      <Table
        columns={columns}
        dataSource={positions}
        rowKey="id"
        loading={loading}
        pagination={{ pageSize: 10 }}
      />

      <Modal
        title={editingPosition ? '编辑职位' : '新建职位'}
        open={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        width={640}
        destroyOnClose
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="职位名称" rules={[{ required: true, message: '请输入职位名称' }]}>
            <Input placeholder="请输入职位名称" />
          </Form.Item>
          <Form.Item name="department" label="所属部门" rules={[{ required: true, message: '请输入所属部门' }]}>
            <Input placeholder="请输入所属部门" />
          </Form.Item>
          <Form.Item name="location" label="工作地点">
            <Input placeholder="请输入工作地点" />
          </Form.Item>
          <Space style={{ width: '100%' }} size="large">
            <Form.Item name="salaryMin" label="最低薪资(K)">
              <InputNumber min={0} placeholder="最低薪资" style={{ width: 180 }} />
            </Form.Item>
            <Form.Item name="salaryMax" label="最高薪资(K)">
              <InputNumber min={0} placeholder="最高薪资" style={{ width: 180 }} />
            </Form.Item>
          </Space>
          <Form.Item name="description" label="职位描述">
            <TextArea rows={4} placeholder="请输入职位描述" />
          </Form.Item>
          <Space style={{ width: '100%' }} size="large">
            <Form.Item name="headcount" label="招聘人数">
              <InputNumber min={1} style={{ width: 180 }} />
            </Form.Item>
            <Form.Item name="urgency" label="紧急程度">
              <Select style={{ width: 180 }}>
                <Option value="normal">普通</Option>
                <Option value="urgent">紧急</Option>
                <Option value="critical">极紧急</Option>
              </Select>
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </AppLayout>
  );
}

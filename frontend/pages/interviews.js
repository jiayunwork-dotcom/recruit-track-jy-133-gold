import { useState, useEffect } from 'react';
import { Table, Button, Modal, Form, Input, Select, InputNumber, DatePicker, TimePicker, Tag, Space, message } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import AppLayout from '../components/Layout';
import { interviewApi, pipelineApi, positionApi } from '../lib/api';
import dayjs from 'dayjs';

const { Option } = Select;

const formatMap = {
  onsite: '现场',
  video: '视频',
  phone: '电话',
};

const statusMap = {
  scheduled: { color: 'processing', text: '已安排' },
  completed: { color: 'success', text: '已完成' },
  cancelled: { color: 'default', text: '已取消' },
};

export default function InterviewsPage() {
  const [interviews, setInterviews] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [form] = Form.useForm();
  const [positions, setPositions] = useState([]);
  const [candidatePositions, setCandidatePositions] = useState([]);

  const fetchInterviews = async () => {
    setLoading(true);
    try {
      const res = await interviewApi.list();
      setInterviews(res.data || []);
    } catch (err) {
      message.error('获取面试列表失败');
    } finally {
      setLoading(false);
    }
  };

  const fetchPositions = async () => {
    try {
      const res = await positionApi.list({ status: 'recruiting' });
      setPositions(res.data || []);
    } catch (err) {
      // ignore
    }
  };

  useEffect(() => {
    fetchInterviews();
    fetchPositions();
  }, []);

  const handlePositionChange = async (positionId) => {
    try {
      const res = await pipelineApi.list({ positionId });
      setCandidatePositions(res.data || []);
    } catch (err) {
      setCandidatePositions([]);
    }
  };

  const handleCreate = () => {
    form.resetFields();
    setModalVisible(true);
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      const scheduledAt = values.date.format('YYYY-MM-DD') + 'T' + values.time.format('HH:mm:ss') + 'Z';

      const data = {
        candidatePositionId: values.candidatePositionId,
        stage: values.stage,
        interviewerIds: values.interviewerIds,
        scheduledAt: scheduledAt,
        duration: values.duration || 60,
        format: values.format,
        location: values.location,
      };

      await interviewApi.create(data);
      message.success('面试安排成功');
      setModalVisible(false);
      fetchInterviews();
    } catch (err) {
      message.error(err.message || '安排失败');
    }
  };

  const handleCancel = async (id) => {
    try {
      await interviewApi.cancel(id);
      message.success('取消成功');
      fetchInterviews();
    } catch (err) {
      message.error('取消失败');
    }
  };

  const columns = [
    {
      title: '面试时间',
      dataIndex: 'scheduledAt',
      key: 'scheduledAt',
      render: (val) => val ? dayjs(val).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: '阶段',
      dataIndex: 'stage',
      key: 'stage',
    },
    {
      title: '面试官',
      dataIndex: 'interviewerIds',
      key: 'interviewerIds',
      render: (ids) => ids && ids.length > 0 ? ids.map((id) => <Tag key={id}>{id}</Tag>) : '-',
    },
    {
      title: '时长(分钟)',
      dataIndex: 'duration',
      key: 'duration',
    },
    {
      title: '形式',
      dataIndex: 'format',
      key: 'format',
      render: (val) => formatMap[val] || val,
    },
    {
      title: '地点/链接',
      dataIndex: 'location',
      key: 'location',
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
          {record.status === 'scheduled' && (
            <Button size="small" type="link" danger onClick={() => handleCancel(record.id)}>取消</Button>
          )}
        </Space>
      ),
    },
  ];

  return (
    <AppLayout>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between' }}>
        <h2 style={{ margin: 0 }}>面试安排</h2>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>安排面试</Button>
      </div>

      <Table
        columns={columns}
        dataSource={interviews}
        rowKey="id"
        loading={loading}
        pagination={{ pageSize: 10 }}
      />

      <Modal
        title="安排面试"
        open={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        width={600}
        destroyOnClose
      >
        <Form form={form} layout="vertical">
          <Form.Item name="positionId" label="选择职位">
            <Select placeholder="请选择职位" onChange={handlePositionChange}>
              {positions.map((pos) => (
                <Option key={pos.id} value={pos.id}>{pos.name}</Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item name="candidatePositionId" label="选择候选人" rules={[{ required: true, message: '请选择候选人' }]}>
            <Select placeholder="请选择候选人">
              {candidatePositions.map((cp) => (
                <Option key={cp.id} value={cp.id}>{cp.candidateName || cp.id}</Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item name="stage" label="面试阶段" rules={[{ required: true, message: '请输入面试阶段' }]}>
            <Input placeholder="如：技术面" />
          </Form.Item>
          <Form.Item name="interviewerIds" label="面试官ID" rules={[{ required: true, message: '请输入面试官' }]}>
            <Select mode="tags" placeholder="输入面试官ID后回车" />
          </Form.Item>
          <Space style={{ width: '100%' }} size="large">
            <Form.Item name="date" label="面试日期" rules={[{ required: true, message: '请选择日期' }]}>
              <DatePicker />
            </Form.Item>
            <Form.Item name="time" label="面试时间" rules={[{ required: true, message: '请选择时间' }]}>
              <TimePicker format="HH:mm" />
            </Form.Item>
          </Space>
          <Space style={{ width: '100%' }} size="large">
            <Form.Item name="duration" label="时长(分钟)">
              <InputNumber min={15} max={480} defaultValue={60} style={{ width: 180 }} />
            </Form.Item>
            <Form.Item name="format" label="面试形式">
              <Select style={{ width: 180 }}>
                <Option value="onsite">现场</Option>
                <Option value="video">视频</Option>
                <Option value="phone">电话</Option>
              </Select>
            </Form.Item>
          </Space>
          <Form.Item name="location" label="地点/会议链接">
            <Input placeholder="面试地点或视频会议链接" />
          </Form.Item>
        </Form>
      </Modal>
    </AppLayout>
  );
}

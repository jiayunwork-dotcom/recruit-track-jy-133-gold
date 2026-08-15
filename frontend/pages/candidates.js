import { useState, useEffect } from 'react';
import { Table, Button, Modal, Form, Input, InputNumber, Select, Tag, Space, message, Popconfirm, Row, Col, ColorPicker } from 'antd';
import { PlusOutlined, DeleteOutlined, LinkOutlined, TagsOutlined, SearchOutlined } from '@ant-design/icons';
import { useRouter } from 'next/router';
import AppLayout from '../components/Layout';
import { candidateApi, positionApi } from '../lib/api';

const { Option } = Select;

const sourceOptions = [
  { value: 'boss', label: 'BOSS直聘' },
  { value: 'lagou', label: '拉勾' },
  { value: 'zhilian', label: '智联招聘' },
  { value: 'liepin', label: '猎聘' },
  { value: 'referral', label: '内推' },
  { value: 'website', label: '官网投递' },
  { value: 'headhunter', label: '猎头' },
  { value: 'other', label: '其他' },
];

const sourceMap = {};
sourceOptions.forEach((s) => { sourceMap[s.value] = s.label; });

const defaultColors = ['#1677ff', '#52c41a', '#faad14', '#ff4d4f', '#722ed1', '#13c2c2', '#eb2f96', '#fa8c16'];

export default function CandidatesPage() {
  const router = useRouter();
  const [candidates, setCandidates] = useState([]);
  const [positions, setPositions] = useState([]);
  const [tags, setTags] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [associateModalVisible, setAssociateModalVisible] = useState(false);
  const [tagModalVisible, setTagModalVisible] = useState(false);
  const [editingCandidate, setEditingCandidate] = useState(null);
  const [selectedCandidate, setSelectedCandidate] = useState(null);
  const [form] = Form.useForm();
  const [associateForm] = Form.useForm();
  const [tagForm] = Form.useForm();

  const [keyword, setKeyword] = useState('');
  const [sourceFilter, setSourceFilter] = useState('');

  const fetchCandidates = async (params = {}) => {
    setLoading(true);
    try {
      const res = await candidateApi.list(params);
      setCandidates(res.data || []);
    } catch (err) {
      message.error('获取候选人列表失败');
    } finally {
      setLoading(false);
    }
  };

  const fetchPositions = async () => {
    try {
      const res = await positionApi.list({ status: 'recruiting' });
      setPositions(res.data || []);
    } catch (err) {}
  };

  const fetchTags = async () => {
    try {
      const res = await candidateApi.getTags();
      setTags(res.data || []);
    } catch (err) {}
  };

  useEffect(() => {
    fetchCandidates();
    fetchPositions();
    fetchTags();
  }, []);

  const handleSearch = () => {
    const params = {};
    if (keyword) params.keyword = keyword;
    if (sourceFilter) params.source = sourceFilter;
    fetchCandidates(params);
  };

  const handleFilterChange = (value) => {
    setSourceFilter(value);
    const params = {};
    if (keyword) params.keyword = keyword;
    if (value) params.source = value;
    fetchCandidates(params);
  };

  const handleReset = () => {
    setKeyword('');
    setSourceFilter('');
    fetchCandidates();
  };

  const getTagColor = (tagName) => {
    const found = tags.find((t) => t.name === tagName);
    return found ? found.color : '#1677ff';
  };

  const handleCreate = () => {
    setEditingCandidate(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingCandidate(record);
    form.setFieldsValue({
      name: record.name,
      phone: record.phone,
      email: record.email,
      currentCompany: record.currentCompany,
      expectedSalary: record.expectedSalary,
      source: record.source,
      tags: record.tags || [],
    });
    setModalVisible(true);
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      if (editingCandidate) {
        await candidateApi.update(editingCandidate.id, values);
        message.success('更新成功');
      } else {
        await candidateApi.create(values);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchCandidates({ keyword, source: sourceFilter });
    } catch (err) {
      if (err.message) {
        message.error(err.message);
      }
    }
  };

  const handleDelete = async (id) => {
    try {
      await candidateApi.delete(id);
      message.success('删除成功');
      fetchCandidates({ keyword, source: sourceFilter });
    } catch (err) {
      message.error('删除失败');
    }
  };

  const handleAssociate = (record) => {
    setSelectedCandidate(record);
    associateForm.resetFields();
    setAssociateModalVisible(true);
  };

  const handleAssociateSubmit = async () => {
    try {
      const values = await associateForm.validateFields();
      await candidateApi.associate(selectedCandidate.id, values.positionId);
      message.success('关联成功');
      setAssociateModalVisible(false);
    } catch (err) {
      message.error(err.message || '关联失败');
    }
  };

  const handleTagCreate = async () => {
    try {
      const values = await tagForm.validateFields();
      const color = typeof values.color === 'string' ? values.color : values.color?.toHexString?.() || '#1677ff';
      await candidateApi.createTag({ name: values.name, color });
      message.success('标签创建成功');
      tagForm.resetFields();
      fetchTags();
    } catch (err) {
      if (err.message) {
        message.error(err.message);
      }
    }
  };

  const handleTagDelete = async (id) => {
    try {
      await candidateApi.deleteTag(id);
      message.success('标签删除成功');
      fetchTags();
    } catch (err) {
      message.error('删除失败');
    }
  };

  const handleNameClick = (record) => {
    router.push(`/candidates/${record.id}`);
  };

  const columns = [
    {
      title: '姓名',
      dataIndex: 'name',
      key: 'name',
      render: (text, record) => (
        <a onClick={() => handleNameClick(record)} style={{ fontWeight: 500 }}>{text}</a>
      ),
    },
    {
      title: '手机',
      dataIndex: 'phone',
      key: 'phone',
    },
    {
      title: '邮箱',
      dataIndex: 'email',
      key: 'email',
    },
    {
      title: '当前公司',
      dataIndex: 'currentCompany',
      key: 'currentCompany',
    },
    {
      title: '期望薪资(K)',
      dataIndex: 'expectedSalary',
      key: 'expectedSalary',
    },
    {
      title: '来源渠道',
      dataIndex: 'source',
      key: 'source',
      render: (val) => sourceMap[val] || val,
    },
    {
      title: '标签',
      dataIndex: 'tags',
      key: 'tags',
      render: (candidateTags) =>
        candidateTags && candidateTags.length > 0
          ? candidateTags.map((tagName) => (
              <Tag key={tagName} color={getTagColor(tagName)}>{tagName}</Tag>
            ))
          : '-',
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space size="small">
          <Button size="small" type="link" onClick={() => handleEdit(record)}>编辑</Button>
          <Button size="small" type="link" icon={<LinkOutlined />} onClick={() => handleAssociate(record)}>关联职位</Button>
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
        <h2 style={{ margin: 0 }}>候选人管理</h2>
        <Space>
          <Button icon={<TagsOutlined />} onClick={() => setTagModalVisible(true)}>标签管理</Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>新增候选人</Button>
        </Space>
      </div>

      <div style={{ marginBottom: 16, display: 'flex', gap: 12, alignItems: 'center' }}>
        <Input
          placeholder="搜索姓名、邮箱、当前公司"
          prefix={<SearchOutlined />}
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          onPressEnter={handleSearch}
          style={{ width: 300 }}
          allowClear
          onClear={handleReset}
        />
        <Select
          placeholder="来源渠道筛选"
          value={sourceFilter || undefined}
          onChange={handleFilterChange}
          style={{ width: 160 }}
          allowClear
          onClear={handleReset}
        >
          {sourceOptions.map((opt) => (
            <Option key={opt.value} value={opt.value}>{opt.label}</Option>
          ))}
        </Select>
        <Button onClick={handleSearch} type="primary">搜索</Button>
        <Button onClick={handleReset}>重置</Button>
      </div>

      <Table
        columns={columns}
        dataSource={candidates}
        rowKey="id"
        loading={loading}
        pagination={{ pageSize: 10 }}
      />

      <Modal
        title={editingCandidate ? '编辑候选人' : '新增候选人'}
        open={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        width={600}
        destroyOnClose
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="姓名" rules={[{ required: true, message: '请输入姓名' }]}>
            <Input placeholder="请输入姓名" />
          </Form.Item>
          <Form.Item name="phone" label="手机">
            <Input placeholder="请输入手机号" />
          </Form.Item>
          <Form.Item name="email" label="邮箱" rules={[{ required: true, message: '请输入邮箱' }]}>
            <Input placeholder="请输入邮箱" />
          </Form.Item>
          <Form.Item name="currentCompany" label="当前公司">
            <Input placeholder="请输入当前公司" />
          </Form.Item>
          <Form.Item name="expectedSalary" label="期望薪资(K)">
            <InputNumber min={0} placeholder="期望薪资" style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="source" label="来源渠道">
            <Select placeholder="请选择来源渠道" allowClear>
              {sourceOptions.map((opt) => (
                <Option key={opt.value} value={opt.value}>{opt.label}</Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item name="tags" label="标签">
            <Select
              mode="multiple"
              placeholder="请选择标签"
              allowClear
              options={tags.map((t) => ({ label: t.name, value: t.name }))}
              tagRender={(props) => {
                const { label, value, closable, onClose } = props;
                const color = getTagColor(value);
                return (
                  <Tag color={color} closable={closable} onClose={onClose} style={{ marginRight: 3 }}>
                    {label}
                  </Tag>
                );
              }}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="关联职位"
        open={associateModalVisible}
        onOk={handleAssociateSubmit}
        onCancel={() => setAssociateModalVisible(false)}
        destroyOnClose
      >
        <Form form={associateForm} layout="vertical">
          <Form.Item name="positionId" label="选择职位" rules={[{ required: true, message: '请选择职位' }]}>
            <Select placeholder="请选择要关联的职位">
              {positions.map((pos) => (
                <Option key={pos.id} value={pos.id}>{pos.name} - {pos.department}</Option>
              ))}
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="标签管理"
        open={tagModalVisible}
        onCancel={() => setTagModalVisible(false)}
        footer={null}
        width={500}
      >
        <div style={{ marginBottom: 16 }}>
          <Row gutter={8}>
            <Col span={8}>
              <Form form={tagForm} layout="vertical">
                <Form.Item name="name" label="标签名称" rules={[{ required: true, message: '请输入标签名称' }]} style={{ marginBottom: 8 }}>
                  <Input placeholder="输入标签名称" />
                </Form.Item>
              </Form>
            </Col>
            <Col span={8}>
              <Form form={tagForm} layout="vertical">
                <Form.Item name="color" label="颜色" initialValue="#1677ff" style={{ marginBottom: 8 }}>
                  <ColorPicker presets={[{ label: '预设颜色', colors: defaultColors }]} />
                </Form.Item>
              </Form>
            </Col>
            <Col span={8} style={{ display: 'flex', alignItems: 'flex-end' }}>
              <Button type="primary" onClick={handleTagCreate} style={{ marginBottom: 8 }}>新建标签</Button>
            </Col>
          </Row>
        </div>

        <div>
          {tags.length === 0 ? (
            <div style={{ textAlign: 'center', color: '#999', padding: '20px 0' }}>暂无标签</div>
          ) : (
            tags.map((tag) => (
              <div key={tag.id} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '6px 0', borderBottom: '1px solid #f0f0f0' }}>
                <Tag color={tag.color} style={{ fontSize: 14, padding: '2px 10px' }}>{tag.name}</Tag>
                <Popconfirm title="确定删除该标签?" onConfirm={() => handleTagDelete(tag.id)}>
                  <Button size="small" type="text" danger icon={<DeleteOutlined />}>删除</Button>
                </Popconfirm>
              </div>
            ))
          )}
        </div>
      </Modal>
    </AppLayout>
  );
}

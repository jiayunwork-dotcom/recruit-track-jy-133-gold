import { useState, useEffect } from 'react';
import { Select, Card, Tag, Button, Space, message, Modal, Form, Input, Radio } from 'antd';
import AppLayout from '../components/Layout';
import { pipelineApi, positionApi } from '../lib/api';

const { TextArea } = Input;

const statusColors = {
  active: 'processing',
  rejected: 'error',
  completed: 'success',
};

export default function PipelinePage() {
  const [positions, setPositions] = useState([]);
  const [selectedPosition, setSelectedPosition] = useState(null);
  const [board, setBoard] = useState([]);
  const [loading, setLoading] = useState(false);
  const [actionModalVisible, setActionModalVisible] = useState(false);
  const [actionTarget, setActionTarget] = useState(null);
  const [actionForm] = Form.useForm();

  const fetchPositions = async () => {
    try {
      const res = await positionApi.list({ status: 'recruiting' });
      setPositions(res.data || []);
    } catch (err) {
      // ignore
    }
  };

  const fetchBoard = async (positionId) => {
    setLoading(true);
    try {
      const res = await pipelineApi.getBoard(positionId);
      setBoard(res.data || []);
    } catch (err) {
      message.error('获取看板失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchPositions();
  }, []);

  useEffect(() => {
    if (selectedPosition) {
      fetchBoard(selectedPosition);
    }
  }, [selectedPosition]);

  const handleAction = (candidate, action) => {
    setActionTarget({ ...candidate, action });
    actionForm.resetFields();
    setActionModalVisible(true);
  };

  const handleActionSubmit = async () => {
    try {
      const values = await actionForm.validateFields();
      await pipelineApi.advance(actionTarget.id, {
        action: actionTarget.action,
        reason: values.reason,
      });
      message.success('操作成功');
      setActionModalVisible(false);
      if (selectedPosition) {
        fetchBoard(selectedPosition);
      }
    } catch (err) {
      message.error(err.message || '操作失败');
    }
  };

  return (
    <AppLayout>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h2 style={{ margin: 0 }}>招聘流水线</h2>
        <Select
          style={{ width: 300 }}
          placeholder="选择职位"
          onChange={(val) => setSelectedPosition(val)}
          value={selectedPosition || undefined}
        >
          {positions.map((pos) => (
            <Select.Option key={pos.id} value={pos.id}>
              {pos.name} - {pos.department}
            </Select.Option>
          ))}
        </Select>
      </div>

      {!selectedPosition ? (
        <div style={{ textAlign: 'center', padding: 60, color: '#999' }}>请先选择一个招聘中的职位</div>
      ) : (
        <div style={{ display: 'flex', gap: 16, overflowX: 'auto', paddingBottom: 16 }}>
          {board.map((column) => (
            <div key={column.stageName} style={{ minWidth: 280, flex: '0 0 280px' }}>
              <Card
                title={
                  <span>
                    {column.stageName === 'rejected' ? '已淘汰' : column.stageName}
                    <Tag style={{ marginLeft: 8 }}>{column.candidates?.length || 0}</Tag>
                  </span>
                }
                size="small"
                style={{ background: '#fafafa' }}
              >
                {column.candidates?.map((c) => (
                  <Card
                    key={c.id}
                    size="small"
                    style={{ marginBottom: 8 }}
                    hoverable
                  >
                    <div style={{ fontWeight: 'bold' }}>{c.candidateName}</div>
                    <div style={{ fontSize: 12, color: '#888' }}>{c.candidateEmail}</div>
                    {c.currentCompany && <div style={{ fontSize: 12, color: '#888' }}>{c.currentCompany}</div>}
                    <Tag color={statusColors[c.status]} style={{ marginTop: 4 }}>
                      {c.status === 'active' ? '进行中' : c.status === 'rejected' ? '已淘汰' : '已完成'}
                    </Tag>
                    <div style={{ marginTop: 8 }}>
                      <Space size={4}>
                        {c.status === 'active' && (
                          <>
                            <Button size="small" type="primary" onClick={() => handleAction(c, 'advance')}>通过</Button>
                            <Button size="small" danger onClick={() => handleAction(c, 'reject')}>淘汰</Button>
                          </>
                        )}
                      </Space>
                    </div>
                  </Card>
                ))}
                {(!column.candidates || column.candidates.length === 0) && (
                  <div style={{ textAlign: 'center', color: '#ccc', padding: 20 }}>暂无</div>
                )}
              </Card>
            </div>
          ))}
        </div>
      )}

      <Modal
        title={actionTarget?.action === 'advance' ? '通过确认' : '淘汰确认'}
        open={actionModalVisible}
        onOk={handleActionSubmit}
        onCancel={() => setActionModalVisible(false)}
        destroyOnClose
      >
        <Form form={actionForm} layout="vertical">
          {actionTarget?.action === 'reject' && (
            <Form.Item name="reason" label="淘汰原因" rules={[{ required: true, message: '请输入淘汰原因' }]}>
              <TextArea rows={3} placeholder="请输入淘汰原因" />
            </Form.Item>
          )}
          {actionTarget?.action === 'advance' && (
            <div>确认将该候选人推进到下一阶段？</div>
          )}
        </Form>
      </Modal>
    </AppLayout>
  );
}

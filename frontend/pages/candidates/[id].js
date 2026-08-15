import { useState, useEffect } from 'react';
import { useRouter } from 'next/router';
import { Card, Descriptions, Tag, Spin, message, Button, Timeline, Empty, Row, Col, Badge } from 'antd';
import { ArrowLeftOutlined, CheckCircleOutlined, CloseCircleOutlined, MinusCircleOutlined, SyncOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import AppLayout from '../../components/Layout';
import { candidateApi } from '../../lib/api';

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

const statusMap = {
  active: { text: '进行中', color: 'processing' },
  completed: { text: '已完成', color: 'success' },
  rejected: { text: '已淘汰', color: 'error' },
  offer: { text: 'Offer', color: 'warning' },
};

const actionMap = {
  advance: { text: '推进', color: 'green' },
  reject: { text: '淘汰', color: 'red' },
  fallback: { text: '回退', color: 'orange' },
};

export default function CandidateDetailPage() {
  const router = useRouter();
  const { id } = router.query;
  const [detail, setDetail] = useState(null);
  const [tags, setTags] = useState([]);
  const [loading, setLoading] = useState(true);

  const fetchData = async () => {
    if (!id) return;
    setLoading(true);
    try {
      const res = await candidateApi.getDetail(id);
      setDetail(res.data);
    } catch (err) {
      message.error('获取候选人详情失败');
    } finally {
      setLoading(false);
    }
  };

  const fetchTags = async () => {
    try {
      const res = await candidateApi.getTags();
      setTags(res.data || []);
    } catch (err) {}
  };

  useEffect(() => {
    if (id) {
      fetchData();
      fetchTags();
    }
  }, [id]);

  const getTagColor = (tagName) => {
    const found = tags.find((t) => t.name === tagName);
    return found ? found.color : '#1677ff';
  };

  if (loading) {
    return (
      <AppLayout>
        <div style={{ textAlign: 'center', padding: '80px 0' }}>
          <Spin size="large" />
        </div>
      </AppLayout>
    );
  }

  if (!detail) {
    return (
      <AppLayout>
        <Empty description="候选人不存在" />
      </AppLayout>
    );
  }

  const { candidate, positions } = detail;

  return (
    <AppLayout>
      <div style={{ marginBottom: 16 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => router.push('/candidates')}>返回列表</Button>
      </div>

      <Card title="基本信息" style={{ marginBottom: 24 }}>
        <Descriptions column={3} bordered>
          <Descriptions.Item label="姓名">{candidate.name}</Descriptions.Item>
          <Descriptions.Item label="手机">{candidate.phone || '-'}</Descriptions.Item>
          <Descriptions.Item label="邮箱">{candidate.email}</Descriptions.Item>
          <Descriptions.Item label="当前公司">{candidate.currentCompany || '-'}</Descriptions.Item>
          <Descriptions.Item label="期望薪资">{candidate.expectedSalary ? `${candidate.expectedSalary}K` : '-'}</Descriptions.Item>
          <Descriptions.Item label="来源渠道">{sourceMap[candidate.source] || candidate.source || '-'}</Descriptions.Item>
          <Descriptions.Item label="标签" span={3}>
            {candidate.tags && candidate.tags.length > 0
              ? candidate.tags.map((tagName) => (
                  <Tag key={tagName} color={getTagColor(tagName)} style={{ fontSize: 13, padding: '2px 8px' }}>{tagName}</Tag>
                ))
              : '-'}
          </Descriptions.Item>
          <Descriptions.Item label="创建时间">{dayjs(candidate.createdAt).format('YYYY-MM-DD HH:mm')}</Descriptions.Item>
          <Descriptions.Item label="更新时间">{dayjs(candidate.updatedAt).format('YYYY-MM-DD HH:mm')}</Descriptions.Item>
        </Descriptions>
      </Card>

      <Card title="关联职位">
        {(!positions || positions.length === 0) ? (
          <Empty description="暂无关联职位" />
        ) : (
          <Row gutter={[16, 16]}>
            {positions.map((pos) => {
              const statusInfo = statusMap[pos.status] || { text: pos.status, color: 'default' };
              return (
                <Col span={24} key={pos.id}>
                  <Card
                    size="small"
                    type="inner"
                    title={
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                        <span style={{ fontWeight: 600 }}>{pos.positionName}</span>
                        <span style={{ color: '#999', fontSize: 13 }}>{pos.department}</span>
                        <Badge status={statusInfo.color} text={statusInfo.text} />
                      </div>
                    }
                  >
                    <div style={{ marginBottom: 12, color: '#666', fontSize: 13 }}>
                      当前阶段：<strong>{pos.currentStage}</strong>
                      {pos.status === 'rejected' && pos.rejectReason && (
                        <span style={{ marginLeft: 16, color: '#ff4d4f' }}>淘汰原因：{pos.rejectReason}</span>
                      )}
                    </div>

                    {pos.stageHistory && pos.stageHistory.length > 0 ? (
                      <div>
                        <div style={{ marginBottom: 8, fontWeight: 500, fontSize: 13 }}>阶段流转历史</div>
                        <Timeline
                          items={pos.stageHistory.map((h) => {
                            const actionInfo = actionMap[h.action] || { text: h.action, color: 'gray' };
                            return {
                              color: actionInfo.color,
                              children: (
                                <div>
                                  <div>
                                    <Tag color={actionInfo.color} style={{ marginRight: 8 }}>{actionInfo.text}</Tag>
                                    <span>{h.fromStage}</span>
                                    <span style={{ margin: '0 8px' }}>→</span>
                                    <span style={{ fontWeight: 500 }}>{h.toStage}</span>
                                  </div>
                                  <div style={{ color: '#999', fontSize: 12, marginTop: 2 }}>
                                    {dayjs(h.createdAt).format('YYYY-MM-DD HH:mm')}
                                    {h.reason && <span style={{ marginLeft: 8, color: '#ff4d4f' }}>原因：{h.reason}</span>}
                                  </div>
                                </div>
                              ),
                            };
                          })}
                        />
                      </div>
                    ) : (
                      <div style={{ color: '#999', fontSize: 13 }}>暂无流转记录</div>
                    )}
                  </Card>
                </Col>
              );
            })}
          </Row>
        )}
      </Card>
    </AppLayout>
  );
}

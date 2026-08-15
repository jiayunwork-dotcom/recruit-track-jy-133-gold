import { useState, useEffect } from 'react';
import { Row, Col, Card, Statistic, Spin } from 'antd';
import { TeamOutlined, ApartmentOutlined, CalendarOutlined, FileProtectOutlined } from '@ant-design/icons';
import AppLayout from '../components/Layout';
import { statsApi } from '../lib/api';

export default function DashboardPage() {
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const res = await statsApi.dashboard();
        setStats(res.data);
      } catch (err) {
        // ignore
      } finally {
        setLoading(false);
      }
    };
    fetchStats();
  }, []);

  if (loading) {
    return (
      <AppLayout>
        <div style={{ textAlign: 'center', padding: 100 }}>
          <Spin size="large" />
        </div>
      </AppLayout>
    );
  }

  return (
    <AppLayout>
      <h2 style={{ marginBottom: 24 }}>数据看板</h2>
      <Row gutter={16}>
        <Col span={6}>
          <Card>
            <Statistic
              title="招聘中职位"
              value={stats?.positionCount || 0}
              prefix={<ApartmentOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="候选人总数"
              value={stats?.candidateCount || 0}
              prefix={<TeamOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="待面试"
              value={stats?.interviewCount || 0}
              prefix={<CalendarOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="待审批Offer"
              value={stats?.offerCount || 0}
              prefix={<FileProtectOutlined />}
            />
          </Card>
        </Col>
      </Row>
    </AppLayout>
  );
}

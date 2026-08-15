import { useState, useEffect } from 'react';
import { Card, Descriptions, Form, Input, Button, Modal, Tag, message } from 'antd';
import { LockOutlined } from '@ant-design/icons';
import AppLayout from '../components/Layout';
import { authApi } from '../lib/api';

const roleMap = {
  hr: { color: 'blue', text: 'HR' },
  interviewer: { color: 'green', text: '面试官' },
  manager: { color: 'orange', text: '部门负责人' },
};

export default function ProfilePage() {
  const [profile, setProfile] = useState(null);
  const [loading, setLoading] = useState(false);
  const [passwordModalVisible, setPasswordModalVisible] = useState(false);
  const [passwordForm] = Form.useForm();
  const [changingPassword, setChangingPassword] = useState(false);

  const fetchProfile = async () => {
    setLoading(true);
    try {
      const res = await authApi.getProfile();
      setProfile(res.data);
    } catch (err) {
      message.error('获取个人信息失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchProfile();
  }, []);

  const handleChangePassword = async () => {
    try {
      const values = await passwordForm.validateFields();
      if (values.newPassword !== values.confirmPassword) {
        message.error('两次输入的新密码不一致');
        return;
      }
      setChangingPassword(true);
      await authApi.changePassword({
        oldPassword: values.oldPassword,
        newPassword: values.newPassword,
      });
      message.success('密码修改成功');
      setPasswordModalVisible(false);
      passwordForm.resetFields();
    } catch (err) {
      if (err.message) {
        message.error(err.message);
      }
    } finally {
      setChangingPassword(false);
    }
  };

  const roleInfo = profile ? (roleMap[profile.role] || { color: 'default', text: profile.role }) : {};

  return (
    <AppLayout>
      <h2 style={{ marginBottom: 24 }}>个人信息</h2>

      <Card loading={loading} style={{ maxWidth: 600 }}>
        <Descriptions column={1} bordered>
          <Descriptions.Item label="用户名">{profile?.username}</Descriptions.Item>
          <Descriptions.Item label="姓名">{profile?.name}</Descriptions.Item>
          <Descriptions.Item label="角色">
            <Tag color={roleInfo.color}>{roleInfo.text}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="部门">{profile?.department || '-'}</Descriptions.Item>
          <Descriptions.Item label="创建时间">
            {profile?.createdAt ? new Date(profile.createdAt).toLocaleString('zh-CN') : '-'}
          </Descriptions.Item>
        </Descriptions>

        <Button
          type="primary"
          icon={<LockOutlined />}
          style={{ marginTop: 24 }}
          onClick={() => setPasswordModalVisible(true)}
        >
          修改密码
        </Button>
      </Card>

      <Modal
        title="修改密码"
        open={passwordModalVisible}
        onOk={handleChangePassword}
        onCancel={() => {
          setPasswordModalVisible(false);
          passwordForm.resetFields();
        }}
        confirmLoading={changingPassword}
        destroyOnClose
      >
        <Form form={passwordForm} layout="vertical">
          <Form.Item
            name="oldPassword"
            label="旧密码"
            rules={[{ required: true, message: '请输入旧密码' }]}
          >
            <Input.Password placeholder="请输入旧密码" />
          </Form.Item>
          <Form.Item
            name="newPassword"
            label="新密码"
            rules={[
              { required: true, message: '请输入新密码' },
              { min: 6, message: '密码至少6位' },
            ]}
          >
            <Input.Password placeholder="请输入新密码（至少6位）" />
          </Form.Item>
          <Form.Item
            name="confirmPassword"
            label="确认新密码"
            rules={[{ required: true, message: '请确认新密码' }]}
          >
            <Input.Password placeholder="请再次输入新密码" />
          </Form.Item>
        </Form>
      </Modal>
    </AppLayout>
  );
}

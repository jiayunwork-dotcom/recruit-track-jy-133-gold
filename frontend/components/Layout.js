import { useState, useEffect } from 'react';
import { Layout, Menu, Dropdown, Avatar, Button } from 'antd';
import {
  DashboardOutlined,
  TeamOutlined,
  UserOutlined,
  ApartmentOutlined,
  CalendarOutlined,
  LogoutOutlined,
  DownOutlined,
  SolutionOutlined,
} from '@ant-design/icons';
import { useRouter } from 'next/router';
import { userStorage } from '../lib/api';

const { Header, Sider, Content } = Layout;

const roleNames = {
  hr: 'HR',
  interviewer: '面试官',
  manager: '部门负责人',
};

const baseMenuItems = [
  { key: '/', icon: <DashboardOutlined />, label: '数据看板' },
  { key: '/positions', icon: <ApartmentOutlined />, label: '职位管理' },
  { key: '/candidates', icon: <TeamOutlined />, label: '候选人管理' },
  { key: '/pipeline', icon: <UserOutlined />, label: '招聘流水线' },
  { key: '/interviews', icon: <CalendarOutlined />, label: '面试安排' },
];

const hrMenuItems = [
  ...baseMenuItems,
  { key: '/users', icon: <SolutionOutlined />, label: '用户管理' },
];

export default function AppLayout({ children }) {
  const [collapsed, setCollapsed] = useState(false);
  const [user, setUser] = useState(null);
  const router = useRouter();

  useEffect(() => {
    const currentUser = userStorage.getUser();
    setUser(currentUser);
  }, []);

  const handleMenuClick = ({ key }) => {
    router.push(key);
  };

  const handleLogout = () => {
    userStorage.clearAll();
    router.push('/login');
  };

  const handleProfileClick = () => {
    router.push('/profile');
  };

  const userMenu = {
    items: [
      {
        key: 'profile',
        icon: <UserOutlined />,
        label: '个人信息',
        onClick: handleProfileClick,
      },
      {
        key: 'logout',
        icon: <LogoutOutlined />,
        label: '退出登录',
        onClick: handleLogout,
      },
    ],
  };

  const menuItems = user && user.role === 'hr' ? hrMenuItems : baseMenuItems;

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed}>
        <div style={{ height: 32, margin: 16, background: 'rgba(255,255,255,0.2)', borderRadius: 6, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#fff', fontWeight: 'bold' }}>
          {collapsed ? 'RT' : '招聘管理'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[router.pathname]}
          items={menuItems}
          onClick={handleMenuClick}
        />
      </Sider>
      <Layout>
        <Header style={{ padding: '0 24px', background: '#fff', boxShadow: '0 1px 4px rgba(0,0,0,0.08)', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2 style={{ margin: 0, lineHeight: '64px' }}>HR招聘流程与候选人追踪系统</h2>
          {user && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
              <div style={{ textAlign: 'right', cursor: 'pointer' }} onClick={handleProfileClick}>
                <div style={{ fontWeight: 500 }}>{user.name}</div>
                <div style={{ fontSize: 12, color: '#666' }}>
                  {roleNames[user.role] || user.role}
                  {user.department && ` · ${user.department}`}
                </div>
              </div>
              <Dropdown menu={userMenu}>
                <div style={{ display: 'flex', alignItems: 'center', cursor: 'pointer' }}>
                  <Avatar icon={<UserOutlined />} />
                  <DownOutlined style={{ fontSize: 12, marginLeft: 4 }} />
                </div>
              </Dropdown>
            </div>
          )}
        </Header>
        <Content style={{ margin: 24, padding: 24, background: '#fff', borderRadius: 8, minHeight: 280 }}>
          {children}
        </Content>
      </Layout>
    </Layout>
  );
}

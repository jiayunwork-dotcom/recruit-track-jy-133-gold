/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  reactStrictMode: true,
  transpilePackages: ['antd', '@ant-design/icons', '@ant-design/cssinjs', 'rc-util', 'rc-picker', 'rc-table', 'rc-field-form', 'rc-input', 'rc-select', 'rc-checkbox', 'rc-menu', 'rc-tabs', 'rc-dropdown', 'rc-tooltip', 'rc-dialog', 'rc-notification', 'rc-trigger', 'rc-motion', 'rc-virtual-list', 'rc-resize-observer', 'rc-overflow', 'rc-switch', 'rc-pagination', 'rc-rate', 'rc-slider', 'rc-tree', 'rc-tree-select', 'rc-cascader', 'rc-upload', 'rc-steps', 'rc-collapse'],
};

module.exports = nextConfig;

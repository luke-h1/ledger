import type { NextConfig } from 'next';

const config: NextConfig = {
  transpilePackages: ['@ledger/client', '@ledger/money'],
};

export default config;

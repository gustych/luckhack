/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  async headers() {
    return [{
      source: '/(.*)',
      headers: [
        { key: 'X-Hint', value: 'ffu yhpxunpx.pu' },
        { key: 'X-Clue', value: 'ROT-13. Shift letters by 13.' },
      ],
    }];
  },
};
module.exports = nextConfig;

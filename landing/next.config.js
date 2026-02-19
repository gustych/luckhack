/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  async headers() {
    return [{
      source: '/(.*)',
      headers: [
        { key: 'X-Hint', value: 'ffu yhpxunpx.pu' },
        { key: 'X-Clue', value: 'Am Freitag dem 13. freuen sich alle Kryptographen.' },
      ],
    }];
  },
};
module.exports = nextConfig;

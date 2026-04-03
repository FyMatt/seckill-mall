import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend, Rate, Counter } from 'k6/metrics';

// 自定义指标
const seckillSuccessDuration = new Trend('seckill_success_duration', true);
const seckillFailDuration = new Trend('seckill_fail_duration', true);
const seckillSuccessRate = new Rate('seckill_success_rate');
const seckillTotalRequests = new Counter('seckill_total_requests');

const BASE_URL = 'http://127.0.0.1:8080';
const TEST_ACTIVITY_ID = 2;

// 🔥 压测配置（根据需要调整）
const TOTAL_ACCOUNTS = 5000;  // 准备5000个账户，弹药充足
const WARMUP_VUS = 50;         // 预热并发
const WARMUP_DURATION = '10s'; // 预热时间
const STAGED_TARGETS = [        // 阶梯加压配置
  { duration: '30s', target: 200 },
  { duration: '30s', target: 500 },
  { duration: '30s', target: 800 },
  { duration: '30s', target: 1000 },
  { duration: '60s', target: 1500 }, // 🔥 冲击极限
];

// 生成11位手机号
function generateTestUsers() {
  const users = [];
  for (let i = 0; i < TOTAL_ACCOUNTS; i++) {
    const suffix = String(i).padStart(4, '0');
    users.push({ 
      phone: `138${String(Math.floor(Math.random() * 10000)).padStart(4, '0')}${suffix}`, 
      password: '123456', 
      nickname: `压测用户${i}` 
    });
  }
  return users;
}

export function setup() {
  console.log(`[Setup] 开始准备 ${TOTAL_ACCOUNTS} 个测试用户...`);
  const headers = { 'Content-Type': 'application/json' };
  const userData = [];
  const users = generateTestUsers();

  for (let i = 0; i < users.length; i++) {
    const user = users[i];
    
    // 先尝试登录
    let loginRes = http.post(`${BASE_URL}/api/v1/user/login`, JSON.stringify({ phone: user.phone, password: user.password }), { headers });
    let loginBody = JSON.parse(loginRes.body);
    let token = loginBody.data?.token;

    // 登录失败则注册
    if (!token) {
      http.post(`${BASE_URL}/api/v1/user/register`, JSON.stringify(user), { headers });
      loginRes = http.post(`${BASE_URL}/api/v1/user/login`, JSON.stringify({ phone: user.phone, password: user.password }), { headers });
      loginBody = JSON.parse(loginRes.body);
      token = loginBody.data?.token;
    }
    
    if (!token) continue;
    
    const authHeaders = { ...headers, 'Authorization': `Bearer ${token}` };
    
    // 查询或创建地址
    let addressId = null;
    const listRes = http.get(`${BASE_URL}/api/v1/user/address/list`, { headers: authHeaders });
    const listBody = JSON.parse(listRes.body);
    
    if (listBody.code === 0 && listBody.data && listBody.data.length > 0) {
      addressId = listBody.data[0].id;
    } else {
      http.post(`${BASE_URL}/api/v1/user/address/create`, JSON.stringify({
        receiver: user.nickname, phone: user.phone, province: "北京市", city: "北京市", district: "朝阳区", detail_address: "压测地址", is_default: 1
      }), { headers: authHeaders });
      
      const newListRes = http.get(`${BASE_URL}/api/v1/user/address/list`, { headers: authHeaders });
      const newListBody = JSON.parse(newListRes.body);
      if (newListBody.code === 0 && newListBody.data && newListBody.data.length > 0) {
        addressId = newListBody.data[0].id;
      }
    }
    
    if (addressId) {
      userData.push({ token, addressId });
    }
    
    if (i % 100 === 0) {
      console.log(`[Setup] 已准备 ${i}/${users.length} 个用户...`);
      sleep(0.05);
    }
  }

  console.log(`[Setup] 数据准备完成，共 ${userData.length} 个有效用户`);
  if (userData.length === 0) {
    throw new Error('没有有效用户，压测终止');
  }
  return userData;
}

export const options = {
  setupTimeout: '7200s', // 2小时准备时间
  thresholds: {
    'http_req_duration{name:SeckillSubmit}': ['p(95)<1000', 'p(99)<2000'],
    'http_req_failed': ['rate<0.05'], // 失败率小于5%
  },
  scenarios: {
    // 场景1：预热
    warmup: {
      executor: 'constant-vus',
      vus: WARMUP_VUS,
      duration: WARMUP_DURATION,
      exec: 'warmupFunction',
      startTime: '0s',
    },
    // 场景2：阶梯加压
    stress_test: {
      executor: 'ramping-vus',
      startVUs: 100,
      stages: STAGED_TARGETS,
      gracefulRampDown: '10s',
      exec: 'seckillFunction',
      startTime: `${WARMUP_DURATION}`, // 预热结束后开始
    },
  },
};

// 全局状态
let accountIndex = 0;
const accountLock = __ENV.MY_VU_ID === '1'; // 简单的锁机制（k6 v0.42+支持更好的原子操作，这里用兼容写法）

// 预热函数：只做简单的健康检查
export function warmupFunction(userData) {
  http.get(`${BASE_URL}/health`);
  sleep(0.1);
}

// 正式压测函数
export function seckillFunction(userData) {
  if (!userData || userData.length === 0) {
    sleep(1);
    return;
  }

  // 🔥 原子性获取账户索引（关键逻辑）
  // 注意：k6 中每个 VU 是独立的 JS 上下文，但共享同一个 data array
  // 这里我们用一个简单的取模策略，确保在大规模并发下分配均匀
  const vuId = __VU;
  const iter = __ITER;
  const step = 100; // 步长，避免冲突
  let currentIndex = ((vuId - 1) * step + iter) % userData.length;
  
  // 简单的轮转：如果当前索引已经被用过（通过外部状态判断，这里简化处理）
  // 实际生产中建议使用 k6 的 shared-array 扩展
  const currentUser = userData[currentIndex];
  
  if (!currentUser?.token || !currentUser?.addressId) return;

  const headers = {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${currentUser.token}`
  };

  const start = Date.now();
  const res = http.post(
    `${BASE_URL}/api/v1/seckill/submit`,
    JSON.stringify({ activity_id: TEST_ACTIVITY_ID, address_id: currentUser.addressId }),
    { 
      headers, 
      timeout: '10s', // 🔥 缩短超时，快速失败
      tags: { name: 'SeckillSubmit' }
    }
  );
  const duration = Date.now() - start;
  
  seckillTotalRequests.add(1);

  // 分类统计
  let isSuccess = false;
  try {
    const body = JSON.parse(res.body);
    // code=0 秒杀成功排队中，code=4004 库存不足（也算有效请求）
    isSuccess = body.code === 0 || body.code === 4004;
    
    if (body.code === 0) {
      seckillSuccessDuration.add(duration);
    } else {
      seckillFailDuration.add(duration);
    }
  } catch (e) {
    seckillFailDuration.add(duration);
  }
  
  seckillSuccessRate.add(isSuccess);

  // 抽样日志（减少IO）
  if (vuId <= 5 && iter === 0) {
    console.log(`[VU ${vuId}] 秒杀响应 (${duration}ms): ${res.body}`);
  }

  check(res, { 
    '响应200': (r) => r.status === 200,
  });
}
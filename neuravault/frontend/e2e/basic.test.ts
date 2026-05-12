import { test, expect } from '@playwright/test';

test.describe('NeuraVault 基本功能测试', () => {
  test('首页应该能正常加载', async ({ page }) => {
    await page.goto('/');
    await expect(page).toHaveTitle(/NeuraVault/);
  });

  test('登录页面应该能正常访问', async ({ page }) => {
    await page.goto('/login');
    await expect(page.locator('h1')).toContainText(/登录/i);
  });

  test('注册页面应该能正常访问', async ({ page }) => {
    await page.goto('/register');
    await expect(page.locator('h1')).toContainText(/注册/i);
  });

  test('浏览资源列表', async ({ page }) => {
    await page.goto('/assets');
    await expect(page.locator('h1')).toContainText(/资源/i);
  });
});

test.describe('用户认证流程', () => {
  test('完整的注册交流程', async ({ page }) => {
    // 跳转到注册页面
    await page.goto('/register');
    
    // 填写注册表单
    await page.fill('input[name="username"]', 'testuser_e2e');
    await page.fill('input[name="email"]', 'testuser_e2e@example.com');
    await page.fill('input[name="password"]', 'Test123456');
    await page.fill('input[name="confirmPassword"]', 'Test123456');
    
    // 提交注册
    await page.click('button[type="submit"]');
    
    // 等待跳转
    await page.waitForURL(/\/assets/);
    
    // 验证登录成功
    await expect(page.locator('body')).toContainText(/欢迎/i);
  });

  test('登录交流程', async ({ page }) => {
    // 跳转到登录页面
    await page.goto('/login');
    
    // 填写登录表单
    await page.fill('input[name="email"]', 'testuser_e2e@example.com');
    await page.fill('input[name="password"]', 'Test123456');
    
    // 提交登录
    await page.click('button[type="submit"]');
    
    // 等待跳转
    await page.waitForURL(/\/assets/);
    
    // 验证登录成功
    await expect(page.locator('body')).toContainText(/欢迎/i);
  });

  test('登出功能', async ({ page }) => {
    // 登录后访问
    await page.goto('/login');
    await page.fill('input[name="email"]', 'testuser_e2e@example.com');
    await page.fill('input[name="password"]', 'Test123456');
    await page.click('button[type="submit"]');
    await page.waitForURL(/\/assets/);
    
    // 点击登出
    // 注意：这里需要根据实际的登出按钮位置调整选择器
    await page.click('button:has-text("登出")');
    
    // 验证已登出
    await page.waitForURL(/\/login|\/$/);
  });
});

test.describe('资源管理', () => {
  test('搜索资源', async ({ page }) => {
    await page.goto('/assets');
    
    // 输入搜索关键词
    await page.fill('input[placeholder*="搜索"]', 'AI');
    await page.press('input[placeholder*="搜索"]', 'Enter');
    
    // 等待搜索结果
    await page.waitForSelector('[data-testid="asset-list"]');
  });

  test('查看资源详情', async ({ page }) => {
    await page.goto('/assets');
    
    // 点击第一个资源
    await page.click('[data-testid="asset-item"]:first-child');
    
    // 等待详情页加载
    await page.waitForSelector('[data-testid="asset-detail"]');
  });
});

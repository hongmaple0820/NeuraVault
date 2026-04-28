export const Header: React.FC = () => {
  const { isAuthenticated, user, logout } = useUserStore();
  const router = useRouter();

  const handleLogout = () => {
    logout();
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    router.push('/');
    message.success('已退出登录');
  };

  return (
    <header className="bg-white shadow-sm sticky top-0 z-50">
      <div className="max-w-7xl mx-auto px-4 py-4">
        <div className="flex justify-between items-center">
          <h1 className="text-2xl font-bold text-blue-600">NeuraVault</h1>
          
          <nav className="flex items-center gap-6">
            <a href="/" className="text-gray-600 hover:text-blue-600">首页</a>
            <a href="/assets" className="text-gray-600 hover:text-blue-600">资源</a>
            
            {isAuthenticated ? (
              <>
                <a href="/dashboard" className="text-gray-600 hover:text-blue-600">
                  创作者中心
                </a>
                <Dropdown menu={{ items: [
                  { key: 'profile', label: '个人中心', onClick: () => router.push('/dashboard') },
                  { key: 'logout', label: '退出登录', onClick: handleLogout },
                ]}}>
                  <span className="cursor-pointer hover:text-blue-600">
                    {user?.username}
                  </span>
                </Dropdown>
              </>
            ) : (
              <>
                <Button onClick={() => router.push('/login')}>登录</Button>
                <Button type="primary" onClick={() => router.push('/register')}>注册</Button>
              </>
            )}
          </nav>
        </div>
      </div>
    </header>
  );
};

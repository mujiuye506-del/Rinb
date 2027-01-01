"""Optional Linux PTY test. Requires pexpect, uses an isolated user directory."""
import os
import tempfile
import pexpect

with tempfile.TemporaryDirectory() as tmp:
    def launch():
        child = pexpect.spawn(os.path.abspath('./rinb'), args=['shell'], cwd=tmp, env=dict(os.environ, RINB_LANG="zh-CN", HOME=tmp, XDG_CONFIG_HOME=tmp,
                              TERM='xterm'), encoding='utf-8', timeout=5)
        child.expect_exact('身份执行')
        child.expect(r' [#$] ')
        return child

    child = launch()
    child.sendline('set -rinb')
    child.expect_exact('选择 > ')
    child.sendline('2')
    child.expect_exact('新命令名 > ')
    child.sendline('mytest')
    child.expect_exact('不加引号）> ')
    child.sendline('printf')
    child.expect_exact('空行完成）> ')
    child.sendline('cmd=%s;')
    child.expect_exact('空行完成）> ')
    child.sendline('$(touch BAD) hello')
    child.expect_exact('空行完成）> ')
    child.sendline('')
    child.expect_exact('已添加 mytest')
    child.expect_exact('选择 > ')
    child.sendline('0')
    child.expect(r' [#$] ')
    child.sendline('set -- one two; echo "count=$#"')
    child.expect_exact('count=2')
    child.sendline('mytest')
    child.expect_exact('cmd=$(touch BAD) hello;')
    child.sendline('exit')
    child.expect(pexpect.EOF)
    child = launch()
    child.sendline('mytest')
    child.expect_exact('cmd=$(touch BAD) hello;')
    child.sendline('set -rinb')
    child.expect_exact('选择 > ')
    child.sendline('3')
    child.expect_exact('自定义命令 > ')
    child.sendline('mytest')
    child.expect_exact('[y/N] ')
    child.sendline('y')
    child.expect_exact('选择 > ')
    child.sendline('0')
    child.sendline('exit')
    child.expect(pexpect.EOF)
    assert not os.path.exists(os.path.join(tmp, 'rinb/commands/mytest'))
    assert not os.path.exists(os.path.join(tmp, 'BAD'))
    print("Rinb interactive settings PASS")

    # Use a fresh process after each saved preference. Do not touch real settings.
    def settings():
        env = dict(os.environ, HOME=tmp, XDG_CONFIG_HOME=tmp, TERM='xterm', LC_ALL='C.UTF-8')
        env.pop("RINB_LANG", None)
        return pexpect.spawn(os.path.abspath('./rinb'), ['settings'], cwd=tmp, env=env,
                             encoding='utf-8', timeout=6)

    for current, choice, following in [
        ('Settings', '3', '套件管理員'), ('套件管理員', '4', '套件管理器'),
        ('套件管理器', '2', '包管理器'), ('包管理器', '5', 'Settings'),
        ('Settings', '1', 'Settings')
    ]:
        child = settings()
        child.expect_exact(current)
        child.sendline('7')
        child.expect_exact('English')
        child.sendline(choice)
        child.expect_exact(following)
        child.sendline('0')
        child.expect(r' [#$] ')
        child.sendline('exit')
        child.expect(pexpect.EOF)
    with open(os.path.join(tmp, 'rinb/language')) as config:
        assert config.read().strip() == 'auto'
    print("Saved languages and return to system default PASS")

    child = settings()
    child.expect_exact('Choice > ')
    child.send('\x1b[A\x1b[A\r')
    child.expect_exact('Language > ')
    child.send('\x1b')
    child.expect_exact('Choice > ')
    child.send('\r')
    child.expect_exact('Language > ')
    child.send('\x1b[B\r')
    child.expect_exact('选择 > ')
    child.send('\x1b')
    child.expect(r' [#$] ')
    child.sendline('exit')
    child.expect(pexpect.EOF)
    with open(os.path.join(tmp, 'rinb/language')) as config:
        assert config.read().strip() == 'zh-CN'
    print("Arrow navigation, Enter, Esc and remembered row PASS")

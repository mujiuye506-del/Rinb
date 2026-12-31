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

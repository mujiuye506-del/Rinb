# Code signing policy · 代码签名政策

**v0.5.0 is unsigned.** Rinb plans to apply to [SignPath Foundation](https://signpath.org/) for free OSS signing. No certificate, endorsement or signed release is claimed. Verify the [release ZIP](docs/verification.md) independently before running it.

The repository owner [@mujiuye506-del](https://github.com/mujiuye506-del) maintains the code, reviews external changes and decides whether to publish a release. If accepted, the owner will also manually approve each signing request. Contributors with repository write access and signing access must use MFA. Signing will cover only Rinb's own artifacts built from reviewed public source. No upstream programs will be submitted as Rinb code.

The proposed signing process uses the [public build](.github/workflows/test.yml). Sign the helpers before generating extension hashes, sign the launcher after embedding those hashes, then package and verify. Publish a new version for any change to released bytes. We will add the required provider attribution to the release page once signing is active. See the [privacy policy](PRIVACY.md) and [security reporting instructions](SECURITY.md).

**v0.5.0 尚未签名。** 项目计划申请 SignPath Foundation 的免费开源签名服务，目前没有获发证书或获得基金会背书。首次运行前请独立核对下载包。

仓库所有者 @mujiuye506-del 负责维护、审阅外部贡献和发布决策。获批后由其逐次人工批准签名请求。具有仓库写权限和签名权限的成员须使用多因素认证。只提交由公开、已审阅的 Rinb 自有源码构建的程序。第三方程序不以本项目名义送签。

计划先签名辅助程序，再计算分包摘要并编译主程序，最后签名主程序、打包和复核。签名启用后在发行页署名。已发布附件如需改变，另发新版本。

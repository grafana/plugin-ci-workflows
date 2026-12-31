# Changelog

## [13.0.3](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v13.0.2...ci-cd-workflows/v13.0.3) (2026-12-31)


### 🐛 Bug Fixes

* **ci:** honor dist-artifacts-prefix in playwright and check downloaded artifacts ([#1330](https://github.com/grafana/plugin-ci-workflows/issues/1330)) ([98ea358](https://github.com/grafana/plugin-ci-workflows/commit/98ea3584099bc81bbbf5931e9271351ae275778e))
* **ci:** only build unsigned plugins for dev when allow-unsigned is set ([#1537](https://github.com/grafana/plugin-ci-workflows/issues/1537)) ([e793edc](https://github.com/grafana/plugin-ci-workflows/commit/e793edca680df052923eb47635d9688b02f0abd2))
* **security/unknown/tests/simple-backend:** update module golang.org/x/net to v0.64.0 [security] ([#1490](https://github.com/grafana/plugin-ci-workflows/issues/1490)) ([8e7089e](https://github.com/grafana/plugin-ci-workflows/commit/8e7089e30f6255e21483a203ad1c4c6f1e20050e))


### ⚡ Performance Improvements

* **tests:** speed up act tests ([#1469](https://github.com/grafana/plugin-ci-workflows/issues/1469)) ([496120f](https://github.com/grafana/plugin-ci-workflows/commit/496120f763555798273f0130aa76707da6de7887))


### 🔧 Chores

* **deps:** lock file maintenance ([#1492](https://github.com/grafana/plugin-ci-workflows/issues/1492)) ([9fad322](https://github.com/grafana/plugin-ci-workflows/commit/9fad322de24158f1ce0af9a5dcc331064066f35b))
* **deps:** lock file maintenance ([#1497](https://github.com/grafana/plugin-ci-workflows/issues/1497)) ([331765a](https://github.com/grafana/plugin-ci-workflows/commit/331765acf518becd8d48f1beddf2eab65aeb4022))
* **deps:** lock file maintenance ([#1501](https://github.com/grafana/plugin-ci-workflows/issues/1501)) ([3187e0b](https://github.com/grafana/plugin-ci-workflows/commit/3187e0b85e606312502bb0869e0255f313fd17c3))
* **deps:** lock file maintenance ([#1503](https://github.com/grafana/plugin-ci-workflows/issues/1503)) ([de129ee](https://github.com/grafana/plugin-ci-workflows/commit/de129eed1f283c19e39557e952e3ff3ebac83d14))
* **deps:** lock file maintenance ([#1505](https://github.com/grafana/plugin-ci-workflows/issues/1505)) ([81c8e76](https://github.com/grafana/plugin-ci-workflows/commit/81c8e767211743377cb5c5e9300ecb45b1e70043))
* **deps:** lock file maintenance ([#1510](https://github.com/grafana/plugin-ci-workflows/issues/1510)) ([de473e4](https://github.com/grafana/plugin-ci-workflows/commit/de473e4902270724dbe770a25979c97508fc8fb8))
* **deps:** lock file maintenance ([#1515](https://github.com/grafana/plugin-ci-workflows/issues/1515)) ([17e5719](https://github.com/grafana/plugin-ci-workflows/commit/17e571960e08963222171c460ee2e135c0c8f2c7))
* **deps:** lock file maintenance ([#1522](https://github.com/grafana/plugin-ci-workflows/issues/1522)) ([cd71910](https://github.com/grafana/plugin-ci-workflows/commit/cd719101ac21995662b71162d6a99f903e86589c))
* **deps:** lock file maintenance ([#1525](https://github.com/grafana/plugin-ci-workflows/issues/1525)) ([618bf2a](https://github.com/grafana/plugin-ci-workflows/commit/618bf2a404ee99469abd4acd6f168a28b213a2f5))
* **deps:** lock file maintenance ([#1530](https://github.com/grafana/plugin-ci-workflows/issues/1530)) ([de62897](https://github.com/grafana/plugin-ci-workflows/commit/de62897849425837bdac660cefa60b22b45b2a28))
* **deps:** lock file maintenance ([#1535](https://github.com/grafana/plugin-ci-workflows/issues/1535)) ([224e40d](https://github.com/grafana/plugin-ci-workflows/commit/224e40d4cdbbdd30f18a3ebb47192a8ab5a50985))
* **deps:** lock file maintenance ([#1539](https://github.com/grafana/plugin-ci-workflows/issues/1539)) ([540ea0c](https://github.com/grafana/plugin-ci-workflows/commit/540ea0cd2d4e08e95dff59b583316115c84bf127))
* **deps:** lock file maintenance ([#1540](https://github.com/grafana/plugin-ci-workflows/issues/1540)) ([d217168](https://github.com/grafana/plugin-ci-workflows/commit/d2171682eb84146e2a98a4e4b011b88ff5d2e802))
* **deps:** lock file maintenance ([#1542](https://github.com/grafana/plugin-ci-workflows/issues/1542)) ([6c4cfdd](https://github.com/grafana/plugin-ci-workflows/commit/6c4cfddcbce83afa4c927a328e047c10cfe30ef7))
* **deps:** lock file maintenance ([#1549](https://github.com/grafana/plugin-ci-workflows/issues/1549)) ([8a59ef5](https://github.com/grafana/plugin-ci-workflows/commit/8a59ef590215a283af33676b7c4066d85a7138ab))
* **deps:** lock file maintenance ([#1554](https://github.com/grafana/plugin-ci-workflows/issues/1554)) ([73124c1](https://github.com/grafana/plugin-ci-workflows/commit/73124c1b57e6d98df1c23a3bd2eaa0a2db0072a1))
* **deps:** lock file maintenance ([#1558](https://github.com/grafana/plugin-ci-workflows/issues/1558)) ([b8912a1](https://github.com/grafana/plugin-ci-workflows/commit/b8912a1343ff293689d40fe32654758bd1f666f4))
* **deps:** lock file maintenance ([#1559](https://github.com/grafana/plugin-ci-workflows/issues/1559)) ([fb2f878](https://github.com/grafana/plugin-ci-workflows/commit/fb2f87897cb41c328096ac3cff80fcd0d0433ca8))
* **deps:** lock file maintenance ([#1561](https://github.com/grafana/plugin-ci-workflows/issues/1561)) ([d72cd69](https://github.com/grafana/plugin-ci-workflows/commit/d72cd6925705d936ddfe108e6075c49c20014f5b))
* **deps:** lock file maintenance ([#1563](https://github.com/grafana/plugin-ci-workflows/issues/1563)) ([2fbfc86](https://github.com/grafana/plugin-ci-workflows/commit/2fbfc86fd71b7d3b2cae6c330fea9d5b0e1de9d0))
* **deps:** lock file maintenance ([#1565](https://github.com/grafana/plugin-ci-workflows/issues/1565)) ([bad4ce5](https://github.com/grafana/plugin-ci-workflows/commit/bad4ce5baa8415a8de8f02d70a143b630dac91f7))
* **deps:** lock file maintenance ([#1567](https://github.com/grafana/plugin-ci-workflows/issues/1567)) ([a9bd162](https://github.com/grafana/plugin-ci-workflows/commit/a9bd1629f36243ca41e20db3edbf14d7de27b6b9))
* **deps:** lock file maintenance ([#1569](https://github.com/grafana/plugin-ci-workflows/issues/1569)) ([ef5af56](https://github.com/grafana/plugin-ci-workflows/commit/ef5af565407c857969846ea4b05c94556d6a9555))
* **deps:** lock file maintenance ([#1570](https://github.com/grafana/plugin-ci-workflows/issues/1570)) ([46b74dd](https://github.com/grafana/plugin-ci-workflows/commit/46b74ddddcb9135253eca0449454c86c7ae47646))
* **deps:** lock file maintenance ([#1571](https://github.com/grafana/plugin-ci-workflows/issues/1571)) ([9007f59](https://github.com/grafana/plugin-ci-workflows/commit/9007f59f1c4e9b7d376f6225a6a2cd1a8bb878f8))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.5 ([#1564](https://github.com/grafana/plugin-ci-workflows/issues/1564)) ([4cbf2cb](https://github.com/grafana/plugin-ci-workflows/commit/4cbf2cb451d485ee99949b00c7a0150fd91affe1))
* **deps:** update anthropics/claude-code-action action to v1.0.298 ([#1498](https://github.com/grafana/plugin-ci-workflows/issues/1498)) ([09f9fee](https://github.com/grafana/plugin-ci-workflows/commit/09f9fee5df91d4b9f51e9b3f57f48011ffc47788))
* **deps:** update dependency @grafana/plugin-e2e to v4.2.0 ([#1516](https://github.com/grafana/plugin-ci-workflows/issues/1516)) ([2791bb3](https://github.com/grafana/plugin-ci-workflows/commit/2791bb310272d68238a7f28e0a158fafcd293b2e))
* **deps:** update dependency @grafana/ui to v100 ([#1529](https://github.com/grafana/plugin-ci-workflows/issues/1529)) ([93149f1](https://github.com/grafana/plugin-ci-workflows/commit/93149f176b9f577453d7598d44bf73b7703f2186))
* **deps:** update dependency @playwright/test to v1.66.1 ([#1517](https://github.com/grafana/plugin-ci-workflows/issues/1517)) ([471e420](https://github.com/grafana/plugin-ci-workflows/commit/471e4207cbe611ff0198607e40b6274d5738070c))
* **deps:** update dependency @swc/core to v1.16.31 ([#1506](https://github.com/grafana/plugin-ci-workflows/issues/1506)) ([b5b4bfb](https://github.com/grafana/plugin-ci-workflows/commit/b5b4bfb58eb782bc8714a4568e6f781ec5fa658a))
* **deps:** update dependency @swc/core to v1.16.32 ([#1531](https://github.com/grafana/plugin-ci-workflows/issues/1531)) ([054b1fa](https://github.com/grafana/plugin-ci-workflows/commit/054b1fa757cef96194cfa9513fd68886a9bc9941))
* **deps:** update dependency @types/react to v19.3.4 ([#1507](https://github.com/grafana/plugin-ci-workflows/issues/1507)) ([4f24076](https://github.com/grafana/plugin-ci-workflows/commit/4f24076401ccb2b466493aca6390907eabbf2041))
* **deps:** update dependency eslint-plugin-jsdoc to v65.10.1 ([#1550](https://github.com/grafana/plugin-ci-workflows/issues/1550)) ([a2ead4e](https://github.com/grafana/plugin-ci-workflows/commit/a2ead4e5bd8e49b30f88514db882b6b6143880ff))
* **deps:** update dependency eslint-plugin-jsdoc to v65.10.3 ([#1560](https://github.com/grafana/plugin-ci-workflows/issues/1560)) ([015b5fc](https://github.com/grafana/plugin-ci-workflows/commit/015b5fc0b08398745def933ae989d7ae1adaa6be))
* **deps:** update dependency eslint-plugin-jsdoc to v65.10.4 ([#1566](https://github.com/grafana/plugin-ci-workflows/issues/1566)) ([2574112](https://github.com/grafana/plugin-ci-workflows/commit/257411257667992d4edfcadfb17c637745fc3374))
* **deps:** update dependency eslint-plugin-jsdoc to v65.9.0 ([#1532](https://github.com/grafana/plugin-ci-workflows/issues/1532)) ([c4e3513](https://github.com/grafana/plugin-ci-workflows/commit/c4e351352ed66c3231388dc7ee63c3d546caac66))
* **deps:** update dependency eslint-plugin-jsdoc to v65.9.1 ([#1541](https://github.com/grafana/plugin-ci-workflows/issues/1541)) ([86cd79a](https://github.com/grafana/plugin-ci-workflows/commit/86cd79a5ec5469ab5daaf6c79e5a26326e96183c))
* **deps:** update dependency glob to v15.0.12 ([#1545](https://github.com/grafana/plugin-ci-workflows/issues/1545)) ([184d761](https://github.com/grafana/plugin-ci-workflows/commit/184d76182d36badb4a8ed6cedc6b4ac6fb6df12e))
* **deps:** update dependency glob to v15.0.14 ([#1557](https://github.com/grafana/plugin-ci-workflows/issues/1557)) ([bf17769](https://github.com/grafana/plugin-ci-workflows/commit/bf17769554f58442b1ca1037183c216b9f53cf3d))
* **deps:** update dependency glob to v15.0.16 ([#1562](https://github.com/grafana/plugin-ci-workflows/issues/1562)) ([ee8f73b](https://github.com/grafana/plugin-ci-workflows/commit/ee8f73b829b747a655cfd44d05e62a3640be2614))
* **deps:** update dependency glob to v15.0.17 ([#1568](https://github.com/grafana/plugin-ci-workflows/issues/1568)) ([62354eb](https://github.com/grafana/plugin-ci-workflows/commit/62354ebea1b0f189f88a813f3fde9f1c673805e4))
* **deps:** update dependency glob to v15.0.3 ([#1493](https://github.com/grafana/plugin-ci-workflows/issues/1493)) ([523cbe2](https://github.com/grafana/plugin-ci-workflows/commit/523cbe2c8c5c58d0e062d4f58d8c603892d0ab92))
* **deps:** update dependency glob to v15.0.9 ([#1508](https://github.com/grafana/plugin-ci-workflows/issues/1508)) ([020fbdd](https://github.com/grafana/plugin-ci-workflows/commit/020fbdd338bd4fe2ce8d47cd2823afba8704c896))
* **deps:** update dependency golangci-lint to v2.16.0 ([#1518](https://github.com/grafana/plugin-ci-workflows/issues/1518)) ([a406d5f](https://github.com/grafana/plugin-ci-workflows/commit/a406d5fd8282131ace740d97a61f501d28c9b2f5))
* **deps:** update dependency plugin-validator to v0.57.4 ([#1494](https://github.com/grafana/plugin-ci-workflows/issues/1494)) ([1a9818a](https://github.com/grafana/plugin-ci-workflows/commit/1a9818a53a69ddac179af16d26fbbcede1ef3310))
* **deps:** update dependency plugin-validator to v0.57.7 ([#1509](https://github.com/grafana/plugin-ci-workflows/issues/1509)) ([4a9fc39](https://github.com/grafana/plugin-ci-workflows/commit/4a9fc39e0556ff65793d1112e98d1ef4fd1af2b0))
* **deps:** update dependency plugin-validator to v0.57.9 ([#1546](https://github.com/grafana/plugin-ci-workflows/issues/1546)) ([b74c81e](https://github.com/grafana/plugin-ci-workflows/commit/b74c81e3908af8cf3351243decf8b5d63f482eef))
* **deps:** update dependency prettier to v3.10.3 ([#1502](https://github.com/grafana/plugin-ci-workflows/issues/1502)) ([85653a8](https://github.com/grafana/plugin-ci-workflows/commit/85653a83b912eea438202e92619fd7c2d377649e))
* **deps:** update dependency sass to v1.109.0 ([#1519](https://github.com/grafana/plugin-ci-workflows/issues/1519)) ([c47c76d](https://github.com/grafana/plugin-ci-workflows/commit/c47c76d33e3a08f59ed5f8f5dd859c64296428d4))
* **deps:** update dependency sass to v2 ([#1533](https://github.com/grafana/plugin-ci-workflows/issues/1533)) ([7e2571d](https://github.com/grafana/plugin-ci-workflows/commit/7e2571d3885dcd2ef0d84c749286abee44ebe6ad))
* **deps:** update dependency sass to v2.3.0 ([#1552](https://github.com/grafana/plugin-ci-workflows/issues/1552)) ([5e762d2](https://github.com/grafana/plugin-ci-workflows/commit/5e762d2669a459457fe1ad21c3858ab885bf6855))
* **deps:** update dependency sass-loader to v17.2.0 ([#1520](https://github.com/grafana/plugin-ci-workflows/issues/1520)) ([27a9bd2](https://github.com/grafana/plugin-ci-workflows/commit/27a9bd2f240108f2449f938fd40f2c3f00726aeb))
* **deps:** update dependency trufflehog to v3.100.2 ([#1511](https://github.com/grafana/plugin-ci-workflows/issues/1511)) ([f70d900](https://github.com/grafana/plugin-ci-workflows/commit/f70d900d6a2137d9090d4dc9fc47e7f572ae7062))
* **deps:** update dependency trufflehog to v3.101.0 ([#1553](https://github.com/grafana/plugin-ci-workflows/issues/1553)) ([b701d91](https://github.com/grafana/plugin-ci-workflows/commit/b701d919e2f36fae3bc9389b91db24009add093e))
* **deps:** update dependency webpack to v5.114.1 ([#1521](https://github.com/grafana/plugin-ci-workflows/issues/1521)) ([4bf92bc](https://github.com/grafana/plugin-ci-workflows/commit/4bf92bc4bce77c07a213cbb7b5dac14e672cfa84))
* **deps:** update dependency webpack to v5.114.2 ([#1543](https://github.com/grafana/plugin-ci-workflows/issues/1543)) ([32d860f](https://github.com/grafana/plugin-ci-workflows/commit/32d860fe7882b57b56be3c9f9a681281bddf8fb0))
* **deps:** update dependency webpack-cli to v7.3.3 ([#1495](https://github.com/grafana/plugin-ci-workflows/issues/1495)) ([3df9630](https://github.com/grafana/plugin-ci-workflows/commit/3df96306e42e461020356b184171583f8e2d4f4e))
* **deps:** update dependency webpack-cli to v7.3.4 ([#1547](https://github.com/grafana/plugin-ci-workflows/issues/1547)) ([0e8930d](https://github.com/grafana/plugin-ci-workflows/commit/0e8930dc9e6d9826609910bfedec1a5c9876dfef))
* **deps:** update dependency webpack-cli to v8 ([#1556](https://github.com/grafana/plugin-ci-workflows/issues/1556)) ([1792352](https://github.com/grafana/plugin-ci-workflows/commit/1792352bdeea8c1c8dc99cf8c36eb50d0bd8f9e6))
* **deps:** update eslint config ([#1523](https://github.com/grafana/plugin-ci-workflows/issues/1523)) ([61e333d](https://github.com/grafana/plugin-ci-workflows/commit/61e333d4c12177ae2cbd1e4b9b8c2e117b494274))
* **deps:** update eslint config to v8.77.0 ([#1544](https://github.com/grafana/plugin-ci-workflows/issues/1544)) ([a23ebb8](https://github.com/grafana/plugin-ci-workflows/commit/a23ebb8ba8e9c5eee34cced4ff0c8b9a8cb00d4c))
* **deps:** update golangci/golangci-lint-action action to v10 ([#1534](https://github.com/grafana/plugin-ci-workflows/issues/1534)) ([fe3f0c5](https://github.com/grafana/plugin-ci-workflows/commit/fe3f0c5eec41ebc17bbff2c4ee23c34742130ebf))
* **deps:** update google-github-actions/auth action to v3.1.0 ([#1524](https://github.com/grafana/plugin-ci-workflows/issues/1524)) ([92487d4](https://github.com/grafana/plugin-ci-workflows/commit/92487d4c94904431201150790539c8f7f28ebc89))
* **deps:** update google-github-actions/upload-cloud-storage action to v4 ([#1536](https://github.com/grafana/plugin-ci-workflows/issues/1536)) ([f092eee](https://github.com/grafana/plugin-ci-workflows/commit/f092eee9e29e9e3d9ab29ac94a54f3b7ac3a5eb1))
* **deps:** update googleapis/release-please-action action to v5.0.2 ([#1496](https://github.com/grafana/plugin-ci-workflows/issues/1496)) ([5df29d8](https://github.com/grafana/plugin-ci-workflows/commit/5df29d8dc6c29717d9f2fd61f0eb84d5f24be0ea))
* **deps:** update googleapis/release-please-action action to v5.0.4 ([#1512](https://github.com/grafana/plugin-ci-workflows/issues/1512)) ([7c8793e](https://github.com/grafana/plugin-ci-workflows/commit/7c8793e6b8a49139e755784b0165d5528d39196f))
* **deps:** update grafana monorepo to v13.2.0 ([#975](https://github.com/grafana/plugin-ci-workflows/issues/975)) ([683a3f9](https://github.com/grafana/plugin-ci-workflows/commit/683a3f9092eaa74bbe64a4a5fe7a202bde4f7d74))
* **deps:** update grafana monorepo to v13.3.2 and react to v19 ([#1455](https://github.com/grafana/plugin-ci-workflows/issues/1455)) ([1de2a11](https://github.com/grafana/plugin-ci-workflows/commit/1de2a111d25877bfe181ff933e4c0a00521ec76d))
* **deps:** update grafana monorepo to v13.4.1 ([#1548](https://github.com/grafana/plugin-ci-workflows/issues/1548)) ([6f48b51](https://github.com/grafana/plugin-ci-workflows/commit/6f48b5123429078850e8e7e93ddd0013c4b60e5f))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.303.3 ([#1499](https://github.com/grafana/plugin-ci-workflows/issues/1499)) ([ab74548](https://github.com/grafana/plugin-ci-workflows/commit/ab74548d3df873de9852b2207db717d6bfc8df76))
* **deps:** update module golang.org/x/mod to v0.44.0 ([#1526](https://github.com/grafana/plugin-ci-workflows/issues/1526)) ([3be9b3e](https://github.com/grafana/plugin-ci-workflows/commit/3be9b3eca98ef93037aa46d9ffd5d26e9b45d310))
* **deps:** update peter-evans/create-pull-request action to v8.1.4 ([#1513](https://github.com/grafana/plugin-ci-workflows/issues/1513)) ([d192870](https://github.com/grafana/plugin-ci-workflows/commit/d19287018cc33539908ed6061a94a1dab7bfd6bb))
* **deps:** update pnpm to v12.30.1 ([#1527](https://github.com/grafana/plugin-ci-workflows/issues/1527)) ([7824999](https://github.com/grafana/plugin-ci-workflows/commit/782499931dbdbe32ae2ce8568febe64ff9528517))
* **deps:** update pnpm to v12.31.0 ([#1555](https://github.com/grafana/plugin-ci-workflows/issues/1555)) ([4f802bc](https://github.com/grafana/plugin-ci-workflows/commit/4f802bcfd8a71d8bca070da1d13cb1cc24e4aec5))
* **deps:** update softprops/action-gh-release action to v3.0.6 ([#1500](https://github.com/grafana/plugin-ci-workflows/issues/1500)) ([e9e660b](https://github.com/grafana/plugin-ci-workflows/commit/e9e660bf9a0cde3e65a8e56dae37d880ba627ef5))
* **deps:** update softprops/action-gh-release action to v3.1.0 ([#1528](https://github.com/grafana/plugin-ci-workflows/issues/1528)) ([6989bb0](https://github.com/grafana/plugin-ci-workflows/commit/6989bb010f25cb1322782652a0aaeb280cf1181e))
* **deps:** update softprops/action-gh-release action to v3.1.1 ([#1551](https://github.com/grafana/plugin-ci-workflows/issues/1551)) ([d31a715](https://github.com/grafana/plugin-ci-workflows/commit/d31a71516be0059e1762768a90d53742656635ca))
* **deps:** update step-security/harden-runner action to v2.24.1 ([#1514](https://github.com/grafana/plugin-ci-workflows/issues/1514)) ([3e43b35](https://github.com/grafana/plugin-ci-workflows/commit/3e43b35ffe23eead64db0dbcc8fe2b8dfe3237e7))

## [13.0.2](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v13.0.1...ci-cd-workflows/v13.0.2) (2026-12-10)


### 🐛 Bug Fixes

* **cd:** use checked-out branch for docs publishing ([#1479](https://github.com/grafana/plugin-ci-workflows/issues/1479)) ([f2efc91](https://github.com/grafana/plugin-ci-workflows/commit/f2efc91ae8a4f51ba9df073682e97b4fbf9b0359))


### 🔧 Chores

* **deps:** lock file maintenance ([#1481](https://github.com/grafana/plugin-ci-workflows/issues/1481)) ([9c043ef](https://github.com/grafana/plugin-ci-workflows/commit/9c043ef08b9dac1ed103d8ea6c8648cf22dc1d6f))
* **deps:** lock file maintenance ([#1487](https://github.com/grafana/plugin-ci-workflows/issues/1487)) ([219652f](https://github.com/grafana/plugin-ci-workflows/commit/219652f6ff886e5874c18491e311809e44ce9365))
* **deps:** update actions/setup-node action to v7.2.0 ([#1474](https://github.com/grafana/plugin-ci-workflows/issues/1474)) ([e1cc458](https://github.com/grafana/plugin-ci-workflows/commit/e1cc4586ad91237f1162932b04e3b6ca4dae37c3))
* **deps:** update anthropics/claude-code-action action to v1.0.296 ([#1482](https://github.com/grafana/plugin-ci-workflows/issues/1482)) ([e65c0c1](https://github.com/grafana/plugin-ci-workflows/commit/e65c0c1b79a6f1331e3253dcde3ca089940909ef))
* **deps:** update dependency cspell to v10.7.0 ([#1475](https://github.com/grafana/plugin-ci-workflows/issues/1475)) ([0c2c0fd](https://github.com/grafana/plugin-ci-workflows/commit/0c2c0fde7d983ab006ccd38dab5c06b6ee28cf0f))
* **deps:** update dependency fork-ts-checker-webpack-plugin to v9.2.4 ([#1485](https://github.com/grafana/plugin-ci-workflows/issues/1485)) ([2341150](https://github.com/grafana/plugin-ci-workflows/commit/2341150d7519a5cde43652e59d3193c33dbd6d8b))
* **deps:** update dependency glob to v14.0.8 ([#1463](https://github.com/grafana/plugin-ci-workflows/issues/1463)) ([8a1b308](https://github.com/grafana/plugin-ci-workflows/commit/8a1b30817b3bf3277b8322a29b95c8a92732bf62))
* **deps:** update dependency glob to v15.0.2 ([#1486](https://github.com/grafana/plugin-ci-workflows/issues/1486)) ([7a7998b](https://github.com/grafana/plugin-ci-workflows/commit/7a7998b93076f096e5dddd7a063a8c9a64e657e3))
* **deps:** update eslint config ([#1488](https://github.com/grafana/plugin-ci-workflows/issues/1488)) ([381b28c](https://github.com/grafana/plugin-ci-workflows/commit/381b28cfd75aef63d5bed2c11c1edbbd0431012f))
* **deps:** update module github.com/spf13/afero to v1.16.1 ([#1476](https://github.com/grafana/plugin-ci-workflows/issues/1476)) ([d7a0d64](https://github.com/grafana/plugin-ci-workflows/commit/d7a0d64b98ab38f609fc8505a271ae885fc7eb46))
* **deps:** update pnpm to v12.26.0 ([#1477](https://github.com/grafana/plugin-ci-workflows/issues/1477)) ([a236786](https://github.com/grafana/plugin-ci-workflows/commit/a236786d57b2149a53d15e3f42f5ddfc02dd45ea))
* **deps:** update pnpm to v12.27.0 ([#1483](https://github.com/grafana/plugin-ci-workflows/issues/1483)) ([06cb516](https://github.com/grafana/plugin-ci-workflows/commit/06cb5161044187bbc43c0280ac85cf3f4f8ca7eb))
* **deps:** update step-security/harden-runner action to v2.24.0 ([#1484](https://github.com/grafana/plugin-ci-workflows/issues/1484)) ([8a73f49](https://github.com/grafana/plugin-ci-workflows/commit/8a73f4917d06e6ea5aca3b72b740d21188f8d09f))

## [13.0.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v13.0.0...ci-cd-workflows/v13.0.1) (2026-12-08)


### 🐛 Bug Fixes

* **deps:** update get-vault-secrets to v2.2.1 ([#1467](https://github.com/grafana/plugin-ci-workflows/issues/1467)) ([739baa5](https://github.com/grafana/plugin-ci-workflows/commit/739baa557720de7882a2781782cb463a1e716dd5))
* **security/medium/tests/simple-backend:** update dependency glob to v14 [security] ([#1246](https://github.com/grafana/plugin-ci-workflows/issues/1246)) ([6f508ae](https://github.com/grafana/plugin-ci-workflows/commit/6f508aee482c24e0150fbfeab86a4055c0ca56fb))
* **security/medium/tests/simple-frontend-pnpm:** update dependency glob to v14 [security] ([#1247](https://github.com/grafana/plugin-ci-workflows/issues/1247)) ([f5c1c25](https://github.com/grafana/plugin-ci-workflows/commit/f5c1c25689be5b87138c42ee460f91bdba1bcaeb))
* **security/medium/tests/simple-frontend:** update dependency glob to v14 [security] ([#1249](https://github.com/grafana/plugin-ci-workflows/issues/1249)) ([d5393a3](https://github.com/grafana/plugin-ci-workflows/commit/d5393a3a8da762422d29af1b60bf3dc0ece0199b))


### ✅ Tests

* **ci:** run the playwright registry steps inside act ([#1448](https://github.com/grafana/plugin-ci-workflows/issues/1448)) ([e806668](https://github.com/grafana/plugin-ci-workflows/commit/e80666891004dd7a569d23dda014440003561f6b))


### 🔧 Chores

* **deps:** lock file maintenance ([#1450](https://github.com/grafana/plugin-ci-workflows/issues/1450)) ([76d5af4](https://github.com/grafana/plugin-ci-workflows/commit/76d5af4051037d8df3e0925bbd32a8346d08835c))
* **deps:** lock file maintenance ([#1451](https://github.com/grafana/plugin-ci-workflows/issues/1451)) ([aa79757](https://github.com/grafana/plugin-ci-workflows/commit/aa79757912f5c80e303e464f3f563a6d2ee603fd))
* **deps:** lock file maintenance ([#1457](https://github.com/grafana/plugin-ci-workflows/issues/1457)) ([f91ccca](https://github.com/grafana/plugin-ci-workflows/commit/f91cccaca0cc403bfc85703b3ed1d6ef5f98c65c))
* **deps:** lock file maintenance ([#1458](https://github.com/grafana/plugin-ci-workflows/issues/1458)) ([dca479d](https://github.com/grafana/plugin-ci-workflows/commit/dca479d0117995dea27100d2140807b9c3275194))
* **deps:** lock file maintenance ([#1462](https://github.com/grafana/plugin-ci-workflows/issues/1462)) ([0d2764a](https://github.com/grafana/plugin-ci-workflows/commit/0d2764a6e9fd5fe319a943e48a8ab442036ae4fe))
* **deps:** update anthropics/claude-code-action action to v1.0.294 ([#1452](https://github.com/grafana/plugin-ci-workflows/issues/1452)) ([49934df](https://github.com/grafana/plugin-ci-workflows/commit/49934dfd808b336f7f07e21fc59168d6909131ce))
* **deps:** update anthropics/claude-code-action action to v1.0.295 ([#1459](https://github.com/grafana/plugin-ci-workflows/issues/1459)) ([dd71f67](https://github.com/grafana/plugin-ci-workflows/commit/dd71f67c4dfb7bdc19067bcff640a33888481382))
* **deps:** update dependency @playwright/test to v1.65.2 ([#1453](https://github.com/grafana/plugin-ci-workflows/issues/1453)) ([6761794](https://github.com/grafana/plugin-ci-workflows/commit/67617945edcfc99ec327a7233cf4ff810236ddd0))
* **deps:** update dependency @swc/core to v1.16.30 ([#1460](https://github.com/grafana/plugin-ci-workflows/issues/1460)) ([e8fcd93](https://github.com/grafana/plugin-ci-workflows/commit/e8fcd9343b455361e7ef0b8c925f296aaaa2a14c))
* **deps:** update dependency fork-ts-checker-webpack-plugin to v9.2.3 ([#1461](https://github.com/grafana/plugin-ci-workflows/issues/1461)) ([e7fead9](https://github.com/grafana/plugin-ci-workflows/commit/e7fead9df28481dd781186fa9513bb5e3aea671a))
* **deps:** update dependency plugin-validator to v0.57.2 ([#1464](https://github.com/grafana/plugin-ci-workflows/issues/1464)) ([a8dbbfe](https://github.com/grafana/plugin-ci-workflows/commit/a8dbbfe3279d9a96f2cdcccf7841a207e7a453a7))
* **deps:** update dependency prettier to v3.10.2 ([#1465](https://github.com/grafana/plugin-ci-workflows/issues/1465)) ([ded8ca3](https://github.com/grafana/plugin-ci-workflows/commit/ded8ca3c5dac9e17edea52595a53c5baaf0f4499))
* **deps:** update eslint config ([#1466](https://github.com/grafana/plugin-ci-workflows/issues/1466)) ([9dd480b](https://github.com/grafana/plugin-ci-workflows/commit/9dd480b10ccb6bfeb3a5676ae3c08aae047e46b2))
* **deps:** update grafana/plugin-actions/e2e-version action to v4.0.1 ([#1433](https://github.com/grafana/plugin-ci-workflows/issues/1433)) ([620097c](https://github.com/grafana/plugin-ci-workflows/commit/620097cd9223f4b2cc10790af877b6786d615f9f))
* remove unused frontend-e2e-against-stack action ([#1454](https://github.com/grafana/plugin-ci-workflows/issues/1454)) ([8b336f6](https://github.com/grafana/plugin-ci-workflows/commit/8b336f69ff1668da85c8715aebd3a4eb53f38310))

## [13.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v12.1.1...ci-cd-workflows/v13.0.0) (2026-12-03)


### ⚠ BREAKING CHANGES

* **ci:** default e2e to the grafana oss image ([#1357](https://github.com/grafana/plugin-ci-workflows/issues/1357))
* **cd:** Remove deprecated gcs-only input ([#1346](https://github.com/grafana/plugin-ci-workflows/issues/1346))

### 🎉 Features

* add private-artifacts input to upload plugin ZIPs to a private bucket ([#1372](https://github.com/grafana/plugin-ci-workflows/issues/1372)) ([10854a8](https://github.com/grafana/plugin-ci-workflows/commit/10854a8cd9da6a644c4293bfcdd6f445a0240764))
* **cd:** Remove deprecated gcs-only input ([#1346](https://github.com/grafana/plugin-ci-workflows/issues/1346)) ([8792f8c](https://github.com/grafana/plugin-ci-workflows/commit/8792f8c01001638b24b6c62acbdbeac29ac7da9f))
* **ci:** add opt-in enterprise nightly registry for e2e ([#1392](https://github.com/grafana/plugin-ci-workflows/issues/1392)) ([5d00885](https://github.com/grafana/plugin-ci-workflows/commit/5d008859f54c9420f1a540d49097d325c9bdd2f1))
* **ci:** default e2e to the grafana oss image ([#1357](https://github.com/grafana/plugin-ci-workflows/issues/1357)) ([99b60d8](https://github.com/grafana/plugin-ci-workflows/commit/99b60d86094a6cbc0a52c365a437971f84ff3404))


### 🐛 Bug Fixes

* **cd:** handle existing release tag without an unhandled error ([#1329](https://github.com/grafana/plugin-ci-workflows/issues/1329)) ([675913e](https://github.com/grafana/plugin-ci-workflows/commit/675913e25b9a2298873b4e9e89623b5c9ed2e1e6))
* **ci:** bump plugin-docs-cli to 1.0.0 ([#1341](https://github.com/grafana/plugin-ci-workflows/issues/1341)) ([bc0a5ff](https://github.com/grafana/plugin-ci-workflows/commit/bc0a5ffbc509e0727b340cdc933158a98474c055))
* **ci:** pin renovate-approve to the evaluated commit and mint the token after claude ([#1386](https://github.com/grafana/plugin-ci-workflows/issues/1386)) ([a5c112f](https://github.com/grafana/plugin-ci-workflows/commit/a5c112f7b891136b4f1765eeb5015f56c4b5b4ff))
* **gcs:** disable resumable uploads for plugin artifacts ([#1328](https://github.com/grafana/plugin-ci-workflows/issues/1328)) ([4a20cb4](https://github.com/grafana/plugin-ci-workflows/commit/4a20cb42323d66d58058f48706bb75bdd5475272))
* **renovate:** fix renovate config for plugin-validator ([#1410](https://github.com/grafana/plugin-ci-workflows/issues/1410)) ([96b84bf](https://github.com/grafana/plugin-ci-workflows/commit/96b84bf900060f5e49a41fcaa2e867ce4e369f51))
* **security/medium/tests/simple-backend:** update dependency glob to v13.0.7 [security] ([#1426](https://github.com/grafana/plugin-ci-workflows/issues/1426)) ([af792ec](https://github.com/grafana/plugin-ci-workflows/commit/af792ec64606e16d00ad5055ae6d721e1085c4b0))
* **security/medium/tests/simple-frontend-pnpm:** update dependency glob to v13.0.7 [security] ([#1427](https://github.com/grafana/plugin-ci-workflows/issues/1427)) ([e53890d](https://github.com/grafana/plugin-ci-workflows/commit/e53890d345aea3663cfb93a2faaeb9e8534651bf))
* **security/medium/tests/simple-frontend:** update dependency glob to v13.0.7 [security] ([#1428](https://github.com/grafana/plugin-ci-workflows/issues/1428)) ([3eb301e](https://github.com/grafana/plugin-ci-workflows/commit/3eb301e47e3ab58af4d024ca6fd4743ee0ab4dad))


### ⚡ Performance Improvements

* **playwright:** speed up the e2e workflows ([#1398](https://github.com/grafana/plugin-ci-workflows/issues/1398)) ([b6ccbc4](https://github.com/grafana/plugin-ci-workflows/commit/b6ccbc4618690757e98a88ef967abb2a8bd4b02b))


### 🔧 Chores

* **deps:** bump plugin-validator to v0.54.1 ([#1411](https://github.com/grafana/plugin-ci-workflows/issues/1411)) ([ed7dcea](https://github.com/grafana/plugin-ci-workflows/commit/ed7dcead50739314f227baa287172dc92dc8ccac))
* **deps:** lock file maintenance ([#1326](https://github.com/grafana/plugin-ci-workflows/issues/1326)) ([75082be](https://github.com/grafana/plugin-ci-workflows/commit/75082be6190e2f0e6218fe063c31a64c2952764e))
* **deps:** lock file maintenance ([#1331](https://github.com/grafana/plugin-ci-workflows/issues/1331)) ([9215440](https://github.com/grafana/plugin-ci-workflows/commit/9215440f1784b3fa4ba0222d5ae0734487f4fe6d))
* **deps:** lock file maintenance ([#1332](https://github.com/grafana/plugin-ci-workflows/issues/1332)) ([7a4d716](https://github.com/grafana/plugin-ci-workflows/commit/7a4d71661d8d761f98704dc3b96994e00c5c9a5a))
* **deps:** lock file maintenance ([#1334](https://github.com/grafana/plugin-ci-workflows/issues/1334)) ([45f891e](https://github.com/grafana/plugin-ci-workflows/commit/45f891e2cca54108244ae094c4a6267064fe21cd))
* **deps:** lock file maintenance ([#1335](https://github.com/grafana/plugin-ci-workflows/issues/1335)) ([f640485](https://github.com/grafana/plugin-ci-workflows/commit/f64048549d243f4d8b03038a3a7b1d1ace555d56))
* **deps:** lock file maintenance ([#1337](https://github.com/grafana/plugin-ci-workflows/issues/1337)) ([aac7cd5](https://github.com/grafana/plugin-ci-workflows/commit/aac7cd5ce785adaafc18b1a04437b900b84aba2e))
* **deps:** lock file maintenance ([#1342](https://github.com/grafana/plugin-ci-workflows/issues/1342)) ([4ae5658](https://github.com/grafana/plugin-ci-workflows/commit/4ae5658f4b020a2a3a4b5926a95e71073c1c3205))
* **deps:** lock file maintenance ([#1353](https://github.com/grafana/plugin-ci-workflows/issues/1353)) ([8bfe574](https://github.com/grafana/plugin-ci-workflows/commit/8bfe5749a05bbe6e0d6a0caa256334d516a54d70))
* **deps:** lock file maintenance ([#1363](https://github.com/grafana/plugin-ci-workflows/issues/1363)) ([4156dab](https://github.com/grafana/plugin-ci-workflows/commit/4156dabe3d433cd23bf8e0b0838a79e279cde1fc))
* **deps:** lock file maintenance ([#1364](https://github.com/grafana/plugin-ci-workflows/issues/1364)) ([8bd6984](https://github.com/grafana/plugin-ci-workflows/commit/8bd698466e7f1faf49e3476ca87955b041d259d7))
* **deps:** lock file maintenance ([#1367](https://github.com/grafana/plugin-ci-workflows/issues/1367)) ([549c9bd](https://github.com/grafana/plugin-ci-workflows/commit/549c9bd58a893baf6f0bf26889289601fe536dd4))
* **deps:** lock file maintenance ([#1374](https://github.com/grafana/plugin-ci-workflows/issues/1374)) ([5f1628f](https://github.com/grafana/plugin-ci-workflows/commit/5f1628f012c588cc97bc6bb5006e63077b143cd1))
* **deps:** lock file maintenance ([#1375](https://github.com/grafana/plugin-ci-workflows/issues/1375)) ([7055f23](https://github.com/grafana/plugin-ci-workflows/commit/7055f23f081a5107c945e28f2d2d9df5fa825903))
* **deps:** lock file maintenance ([#1377](https://github.com/grafana/plugin-ci-workflows/issues/1377)) ([f496e1f](https://github.com/grafana/plugin-ci-workflows/commit/f496e1f89914afa2ffd10d941997d4daa50ba0a8))
* **deps:** lock file maintenance ([#1381](https://github.com/grafana/plugin-ci-workflows/issues/1381)) ([4ccdb15](https://github.com/grafana/plugin-ci-workflows/commit/4ccdb15e2b28dfe86a9ef57795f0ec570f212c77))
* **deps:** lock file maintenance ([#1394](https://github.com/grafana/plugin-ci-workflows/issues/1394)) ([7f313c6](https://github.com/grafana/plugin-ci-workflows/commit/7f313c65f74d3f60d595f0a67515774f8cebed74))
* **deps:** lock file maintenance ([#1406](https://github.com/grafana/plugin-ci-workflows/issues/1406)) ([dac4ed5](https://github.com/grafana/plugin-ci-workflows/commit/dac4ed53359c575cb04036a0a436372e90f002fd))
* **deps:** lock file maintenance ([#1413](https://github.com/grafana/plugin-ci-workflows/issues/1413)) ([1b384ac](https://github.com/grafana/plugin-ci-workflows/commit/1b384acbe832dfeda49246dd74985aacce9a488d))
* **deps:** lock file maintenance ([#1415](https://github.com/grafana/plugin-ci-workflows/issues/1415)) ([16a7730](https://github.com/grafana/plugin-ci-workflows/commit/16a7730eb126d47c552abd9ec790d577cba10780))
* **deps:** lock file maintenance ([#1430](https://github.com/grafana/plugin-ci-workflows/issues/1430)) ([9dea007](https://github.com/grafana/plugin-ci-workflows/commit/9dea00727e8454ccedaa2cde4b44c1d6ba1a4ab5))
* **deps:** lock file maintenance ([#1437](https://github.com/grafana/plugin-ci-workflows/issues/1437)) ([189e208](https://github.com/grafana/plugin-ci-workflows/commit/189e2088e3b640aefd00d17068547d4e16970be7))
* **deps:** lock file maintenance ([#1438](https://github.com/grafana/plugin-ci-workflows/issues/1438)) ([c9363fa](https://github.com/grafana/plugin-ci-workflows/commit/c9363fa0ea9f653fe09b87594b1e806a42311582))
* **deps:** lock file maintenance ([#1440](https://github.com/grafana/plugin-ci-workflows/issues/1440)) ([473400d](https://github.com/grafana/plugin-ci-workflows/commit/473400d23b95f41bfe9dcf222a09411f0ba61c63))
* **deps:** lock file maintenance ([#1447](https://github.com/grafana/plugin-ci-workflows/issues/1447)) ([e2eeecd](https://github.com/grafana/plugin-ci-workflows/commit/e2eeecd882896d248529500f3353878e0eef0277))
* **deps:** update actions/setup-go action to v7.1.0 ([#1383](https://github.com/grafana/plugin-ci-workflows/issues/1383)) ([379b4dc](https://github.com/grafana/plugin-ci-workflows/commit/379b4dccb2e09dfd31e97ae35443c2dd945d43d2))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.3 ([#1395](https://github.com/grafana/plugin-ci-workflows/issues/1395)) ([7fc0633](https://github.com/grafana/plugin-ci-workflows/commit/7fc06336e3161b976a3380ac8201601eca2e991b))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.4 ([#1416](https://github.com/grafana/plugin-ci-workflows/issues/1416)) ([9190c06](https://github.com/grafana/plugin-ci-workflows/commit/9190c067950e28ed683c09fbecd7251b46119a73))
* **deps:** update anthropics/claude-code-action action to v1.0.275 ([#1338](https://github.com/grafana/plugin-ci-workflows/issues/1338)) ([3bfeda4](https://github.com/grafana/plugin-ci-workflows/commit/3bfeda4e526cde31ff1014ca9d6a8ac56b329dee))
* **deps:** update anthropics/claude-code-action action to v1.0.276 ([#1354](https://github.com/grafana/plugin-ci-workflows/issues/1354)) ([d8c9f94](https://github.com/grafana/plugin-ci-workflows/commit/d8c9f9401d02357ebab55a6f1545093267e21ed5))
* **deps:** update anthropics/claude-code-action action to v1.0.284 ([#1378](https://github.com/grafana/plugin-ci-workflows/issues/1378)) ([c11d6fa](https://github.com/grafana/plugin-ci-workflows/commit/c11d6fa18aa9327ce14da4b9b642a5428120d13e))
* **deps:** update anthropics/claude-code-action action to v1.0.286 ([#1396](https://github.com/grafana/plugin-ci-workflows/issues/1396)) ([fb5b9c5](https://github.com/grafana/plugin-ci-workflows/commit/fb5b9c5c24b2764dd68ad61c3a84f9a85beab202))
* **deps:** update anthropics/claude-code-action action to v1.0.290 ([#1417](https://github.com/grafana/plugin-ci-workflows/issues/1417)) ([621f6fd](https://github.com/grafana/plugin-ci-workflows/commit/621f6fd7b8a01a98e3c6dddef9a8b3febb2f3383))
* **deps:** update dependency @grafana/plugin-docs-cli to v0.14.1 ([#1317](https://github.com/grafana/plugin-ci-workflows/issues/1317)) ([6355145](https://github.com/grafana/plugin-ci-workflows/commit/635514525fc952d1e867c9ddea36bf9d80b85912))
* **deps:** update dependency @grafana/plugin-e2e to v4 ([#1323](https://github.com/grafana/plugin-ci-workflows/issues/1323)) ([46b0789](https://github.com/grafana/plugin-ci-workflows/commit/46b078910295f1bedc70a9cdeba38ffb67cef0e6))
* **deps:** update dependency @grafana/plugin-e2e to v4.1.1 ([#1384](https://github.com/grafana/plugin-ci-workflows/issues/1384)) ([8a5450f](https://github.com/grafana/plugin-ci-workflows/commit/8a5450f95c8668abe03735a57a6c3414d02178c4))
* **deps:** update dependency @playwright/test to v1.65.0 ([#1318](https://github.com/grafana/plugin-ci-workflows/issues/1318)) ([76e335f](https://github.com/grafana/plugin-ci-workflows/commit/76e335fb19adb35ddcab34c5dfa45c1d0f85883e))
* **deps:** update dependency @playwright/test to v1.65.1 ([#1355](https://github.com/grafana/plugin-ci-workflows/issues/1355)) ([a5bfc7b](https://github.com/grafana/plugin-ci-workflows/commit/a5bfc7b3e5f4e2b6e1239c8b6c488a81a1c590f1))
* **deps:** update dependency @stylistic/eslint-plugin to v6 ([#1362](https://github.com/grafana/plugin-ci-workflows/issues/1362)) ([7fe2b42](https://github.com/grafana/plugin-ci-workflows/commit/7fe2b424ddf019cdc4ac9babb883d0591ecda343))
* **deps:** update dependency @testing-library/jest-dom to v8 ([#1400](https://github.com/grafana/plugin-ci-workflows/issues/1400)) ([8f79261](https://github.com/grafana/plugin-ci-workflows/commit/8f792612dbfa8ac9eb1f82d427d163965b9a4b84))
* **deps:** update dependency @types/react to v19.3.3 ([#1418](https://github.com/grafana/plugin-ci-workflows/issues/1418)) ([d9aa8bf](https://github.com/grafana/plugin-ci-workflows/commit/d9aa8bffadfe54a609b4671540101810cff60afe))
* **deps:** update dependency act to v0.2.98 ([#1368](https://github.com/grafana/plugin-ci-workflows/issues/1368)) ([ed8a0a3](https://github.com/grafana/plugin-ci-workflows/commit/ed8a0a39fae7079b0973c7cc0b7374e5f214df0b))
* **deps:** update dependency act to v0.2.99 ([#1431](https://github.com/grafana/plugin-ci-workflows/issues/1431)) ([4326981](https://github.com/grafana/plugin-ci-workflows/commit/4326981e2321633249f555fe17ba7d26f6c998d0))
* **deps:** update dependency cspell to v10.5.0 ([#1360](https://github.com/grafana/plugin-ci-workflows/issues/1360)) ([91763d2](https://github.com/grafana/plugin-ci-workflows/commit/91763d2affc9ed9fad30883ed2d6aae43e727cbf))
* **deps:** update dependency cspell to v10.5.1 ([#1365](https://github.com/grafana/plugin-ci-workflows/issues/1365)) ([fccc73f](https://github.com/grafana/plugin-ci-workflows/commit/fccc73f3b27a73e13b1d1db342028bf3a3a4f733))
* **deps:** update dependency cspell to v10.5.2 ([#1379](https://github.com/grafana/plugin-ci-workflows/issues/1379)) ([ade1352](https://github.com/grafana/plugin-ci-workflows/commit/ade135234e5bd1d384e8adc0c8ff54a23c8815e5))
* **deps:** update dependency cspell to v10.6.0 ([#1434](https://github.com/grafana/plugin-ci-workflows/issues/1434)) ([fa6417d](https://github.com/grafana/plugin-ci-workflows/commit/fa6417d042d9d0f4beaa4dcc0f5fec6687cbce33))
* **deps:** update dependency eslint-plugin-jsdoc to v65.4.6 ([#1356](https://github.com/grafana/plugin-ci-workflows/issues/1356)) ([5399bf8](https://github.com/grafana/plugin-ci-workflows/commit/5399bf8e751558de4e7c51f9247fcce49fbe7e95))
* **deps:** update dependency eslint-plugin-jsdoc to v65.4.7 ([#1359](https://github.com/grafana/plugin-ci-workflows/issues/1359)) ([bf2620e](https://github.com/grafana/plugin-ci-workflows/commit/bf2620ef0dbdfdbd4556d27ecf5b83292fc434ba))
* **deps:** update dependency eslint-plugin-jsdoc to v65.4.8 ([#1369](https://github.com/grafana/plugin-ci-workflows/issues/1369)) ([7cf3e47](https://github.com/grafana/plugin-ci-workflows/commit/7cf3e479a3f34e865c0a3c89d09bf2e9d88e96ac))
* **deps:** update dependency eslint-plugin-jsdoc to v65.4.9 ([#1371](https://github.com/grafana/plugin-ci-workflows/issues/1371)) ([5f48d3c](https://github.com/grafana/plugin-ci-workflows/commit/5f48d3c3069b504b3b345a639fcd9e83369a710d))
* **deps:** update dependency eslint-plugin-jsdoc to v65.5.1 ([#1397](https://github.com/grafana/plugin-ci-workflows/issues/1397)) ([a14da4a](https://github.com/grafana/plugin-ci-workflows/commit/a14da4a35c68699c87477b3a6d8d1f026fbde5fd))
* **deps:** update dependency eslint-plugin-jsdoc to v65.5.2 ([#1403](https://github.com/grafana/plugin-ci-workflows/issues/1403)) ([cb51621](https://github.com/grafana/plugin-ci-workflows/commit/cb5162174af9fac6797792745cf9a74130c32a3e))
* **deps:** update dependency eslint-plugin-jsdoc to v65.5.3 ([#1407](https://github.com/grafana/plugin-ci-workflows/issues/1407)) ([4afcb85](https://github.com/grafana/plugin-ci-workflows/commit/4afcb853f22e9c3fde6140be769fdcfe17b9d9e7))
* **deps:** update dependency eslint-plugin-jsdoc to v65.6.0 ([#1435](https://github.com/grafana/plugin-ci-workflows/issues/1435)) ([f20a882](https://github.com/grafana/plugin-ci-workflows/commit/f20a8824a5c87ef36537c129d30a2c97d23c2592))
* **deps:** update dependency eslint-plugin-jsdoc to v65.6.1 ([#1439](https://github.com/grafana/plugin-ci-workflows/issues/1439)) ([5da94da](https://github.com/grafana/plugin-ci-workflows/commit/5da94da8d2e0bfe6ca412972c02bee1efe1cde54))
* **deps:** update dependency eslint-plugin-jsdoc to v65.6.2 ([#1444](https://github.com/grafana/plugin-ci-workflows/issues/1444)) ([19fbe41](https://github.com/grafana/plugin-ci-workflows/commit/19fbe41d753c6ff21cf3eba26affcc4b3d8ae2be))
* **deps:** update dependency fork-ts-checker-webpack-plugin to v9.1.1 ([#1370](https://github.com/grafana/plugin-ci-workflows/issues/1370)) ([6e85299](https://github.com/grafana/plugin-ci-workflows/commit/6e85299b3833f007a5c132d5bf901e4a63fee104))
* **deps:** update dependency glob to v14.0.6 ([#1339](https://github.com/grafana/plugin-ci-workflows/issues/1339)) ([435a2fa](https://github.com/grafana/plugin-ci-workflows/commit/435a2fa4f631d595dccaee0425fd50398736cedf))
* **deps:** update dependency glob to v14.0.7 ([#1441](https://github.com/grafana/plugin-ci-workflows/issues/1441)) ([e3b8069](https://github.com/grafana/plugin-ci-workflows/commit/e3b80691aa518e5b3ba506eaa12148dbc93f1dc7))
* **deps:** update dependency glob to v15 ([#1446](https://github.com/grafana/plugin-ci-workflows/issues/1446)) ([b6f0bcb](https://github.com/grafana/plugin-ci-workflows/commit/b6f0bcbae47dcf4b52df64990fce531e64ab6d7b))
* **deps:** update dependency plugin-validator to v0.57.0 ([#1424](https://github.com/grafana/plugin-ci-workflows/issues/1424)) ([50964d9](https://github.com/grafana/plugin-ci-workflows/commit/50964d99560b61a6f6a792b75c7bd409e0cc9f11))
* **deps:** update dependency plugin-validator to v0.57.1 ([#1445](https://github.com/grafana/plugin-ci-workflows/issues/1445)) ([6b559f1](https://github.com/grafana/plugin-ci-workflows/commit/6b559f1e564f27af13a635cb1ea9f5228ebbb42d))
* **deps:** update dependency prettier to v3.10.1 ([#1347](https://github.com/grafana/plugin-ci-workflows/issues/1347)) ([39f1689](https://github.com/grafana/plugin-ci-workflows/commit/39f16892a0e46816b252561406834ad2aa96147c))
* **deps:** update dependency sass to v1.108.1 ([#1319](https://github.com/grafana/plugin-ci-workflows/issues/1319)) ([c086a0f](https://github.com/grafana/plugin-ci-workflows/commit/c086a0f7ebd0b795cf4bb22c0b10af19911c7c3b))
* **deps:** update dependency sass to v1.108.2 ([#1340](https://github.com/grafana/plugin-ci-workflows/issues/1340)) ([be11d42](https://github.com/grafana/plugin-ci-workflows/commit/be11d42f19e37105ccdc11b5adffa96a91965a58))
* **deps:** update dependency sass-loader to v17.1.1 ([#1387](https://github.com/grafana/plugin-ci-workflows/issues/1387)) ([65de1a7](https://github.com/grafana/plugin-ci-workflows/commit/65de1a794ea778b5b9351ba3fece6b5d2a7a696e))
* **deps:** update dependency trufflehog to v3.100.0 ([#1385](https://github.com/grafana/plugin-ci-workflows/issues/1385)) ([bb1fa79](https://github.com/grafana/plugin-ci-workflows/commit/bb1fa799b5a45196d1dd65ba5fdeeaa30069e802))
* **deps:** update dependency trufflehog to v3.100.1 ([#1419](https://github.com/grafana/plugin-ci-workflows/issues/1419)) ([68fe7af](https://github.com/grafana/plugin-ci-workflows/commit/68fe7afa771cefbb52b7bf268f553fb4b0009402))
* **deps:** update dependency trufflehog to v3.99.9 ([#1343](https://github.com/grafana/plugin-ci-workflows/issues/1343)) ([05a3645](https://github.com/grafana/plugin-ci-workflows/commit/05a3645c09a89acddf3f05590f9ddcdcc276be0e))
* **deps:** update dependency webpack to v5.113.0 ([#1388](https://github.com/grafana/plugin-ci-workflows/issues/1388)) ([a8d8e10](https://github.com/grafana/plugin-ci-workflows/commit/a8d8e10f0cb132c28811b54dc7901cac5cf44a5c))
* **deps:** update eslint config ([#1389](https://github.com/grafana/plugin-ci-workflows/issues/1389)) ([6929226](https://github.com/grafana/plugin-ci-workflows/commit/6929226ba90d0aa67db8030ebc653d8d5b2b83a6))
* **deps:** update eslint config ([#1420](https://github.com/grafana/plugin-ci-workflows/issues/1420)) ([7a51418](https://github.com/grafana/plugin-ci-workflows/commit/7a514181e20dcf23f673e8bf0417581444c28ee8))
* **deps:** update eslint config to v8.72.2 ([#1344](https://github.com/grafana/plugin-ci-workflows/issues/1344)) ([9972ba8](https://github.com/grafana/plugin-ci-workflows/commit/9972ba8e2a9954a2f822b5041b06fd67b4571e43))
* **deps:** update grafana/plugin-actions/package-manager-detect action to v1.1.1 ([#1409](https://github.com/grafana/plugin-ci-workflows/issues/1409)) ([d8ac8d9](https://github.com/grafana/plugin-ci-workflows/commit/d8ac8d913a2f4173a1aed6e3068f176084e0814d))
* **deps:** update grafana/plugin-actions/wait-for-grafana action to v1.0.5 ([#1408](https://github.com/grafana/plugin-ci-workflows/issues/1408)) ([db24977](https://github.com/grafana/plugin-ci-workflows/commit/db2497761945bc0befebf6d1f736e599095cd9f9))
* **deps:** update mikepenz/action-junit-report action to v6.7.1 ([#1320](https://github.com/grafana/plugin-ci-workflows/issues/1320)) ([b8d7497](https://github.com/grafana/plugin-ci-workflows/commit/b8d74978fb49156f035f08c6dcc13a560b12eb52))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.299.0 ([#1349](https://github.com/grafana/plugin-ci-workflows/issues/1349)) ([6b3be05](https://github.com/grafana/plugin-ci-workflows/commit/6b3be055a8d6eff1812536320872ef7b5bee0f5e))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.302.0 ([#1390](https://github.com/grafana/plugin-ci-workflows/issues/1390)) ([1999bca](https://github.com/grafana/plugin-ci-workflows/commit/1999bca4186645809bd4e25dfed4be8fce0a74e2))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.303.1 ([#1425](https://github.com/grafana/plugin-ci-workflows/issues/1425)) ([2320549](https://github.com/grafana/plugin-ci-workflows/commit/2320549c0662bf917c3bfe8b808dabfcb2057725))
* **deps:** update module golang.org/x/mod to v0.43.0 ([#1350](https://github.com/grafana/plugin-ci-workflows/issues/1350)) ([e5af3a0](https://github.com/grafana/plugin-ci-workflows/commit/e5af3a00176dd593f821d8b389136bed04bb5edf))
* **deps:** update npm to v12.2.3 ([#1382](https://github.com/grafana/plugin-ci-workflows/issues/1382)) ([f2c567a](https://github.com/grafana/plugin-ci-workflows/commit/f2c567ab52ed005235c7955aa6219c48cba45d6f))
* **deps:** update peter-evans/create-pull-request action to v8.1.2 ([#1333](https://github.com/grafana/plugin-ci-workflows/issues/1333)) ([7f163f6](https://github.com/grafana/plugin-ci-workflows/commit/7f163f6dc818b0323a66a44bc5f6aa259f7d7d7b))
* **deps:** update peter-evans/create-pull-request action to v8.1.3 ([#1345](https://github.com/grafana/plugin-ci-workflows/issues/1345)) ([d0346f1](https://github.com/grafana/plugin-ci-workflows/commit/d0346f1b5a1174d25d9c4b92dae8de34c20be900))
* **deps:** update pnpm to v12.18.0 ([#1321](https://github.com/grafana/plugin-ci-workflows/issues/1321)) ([3d88465](https://github.com/grafana/plugin-ci-workflows/commit/3d884658c47d9259848debf7524a0dca16cdf0f5))
* **deps:** update pnpm to v12.20.0 ([#1351](https://github.com/grafana/plugin-ci-workflows/issues/1351)) ([be93164](https://github.com/grafana/plugin-ci-workflows/commit/be93164c2a27042784c0687f9740d17a55434556))
* **deps:** update pnpm to v12.21.0 ([#1361](https://github.com/grafana/plugin-ci-workflows/issues/1361)) ([e2ebe05](https://github.com/grafana/plugin-ci-workflows/commit/e2ebe0512804874bb88170827a909f3520037d16))
* **deps:** update pnpm to v12.22.0 ([#1391](https://github.com/grafana/plugin-ci-workflows/issues/1391)) ([0847974](https://github.com/grafana/plugin-ci-workflows/commit/0847974cd38cc58a5a96cc5c35ba8c59f1c76ef1))
* **deps:** update pnpm to v12.24.0 ([#1432](https://github.com/grafana/plugin-ci-workflows/issues/1432)) ([b019a61](https://github.com/grafana/plugin-ci-workflows/commit/b019a61018524642a6aebd5d8993a397aafd5924))
* **deps:** update pnpm to v12.25.1 ([#1443](https://github.com/grafana/plugin-ci-workflows/issues/1443)) ([237e253](https://github.com/grafana/plugin-ci-workflows/commit/237e2537b321ce663f8e7c1c831a86f00c7e6159))
* **deps:** update softprops/action-gh-release action to v3.0.5 ([#1442](https://github.com/grafana/plugin-ci-workflows/issues/1442)) ([8d7f17b](https://github.com/grafana/plugin-ci-workflows/commit/8d7f17ba0a174a350b886092ec8dd89f52618416))
* **deps:** update step-security/harden-runner action to v2.23.0 ([#1399](https://github.com/grafana/plugin-ci-workflows/issues/1399)) ([7f1016d](https://github.com/grafana/plugin-ci-workflows/commit/7f1016d62eac7dc087c47555f74699faebc7993e))
* **deps:** update yarn to v4.19.0 ([#1404](https://github.com/grafana/plugin-ci-workflows/issues/1404)) ([642f1c9](https://github.com/grafana/plugin-ci-workflows/commit/642f1c9f100de37b1c578bb08c74c4e6e619f32e))

## [12.1.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v12.1.0...ci-cd-workflows/v12.1.1) (2026-11-10)


### 🐛 Bug Fixes

* expose specified secrets to build step ([#1300](https://github.com/grafana/plugin-ci-workflows/issues/1300)) ([cba9e4b](https://github.com/grafana/plugin-ci-workflows/commit/cba9e4b538476e2b91ecd6cc998c0864890a26d7))


### 🔧 Chores

* **deps:** lock file maintenance ([#1292](https://github.com/grafana/plugin-ci-workflows/issues/1292)) ([8789484](https://github.com/grafana/plugin-ci-workflows/commit/8789484e3438e53f507b3acaec8a9cec82074880))
* **deps:** lock file maintenance ([#1296](https://github.com/grafana/plugin-ci-workflows/issues/1296)) ([d2deaeb](https://github.com/grafana/plugin-ci-workflows/commit/d2deaeb65527a7506e8430837f1c795c50d046a9))
* **deps:** lock file maintenance ([#1306](https://github.com/grafana/plugin-ci-workflows/issues/1306)) ([a9225f6](https://github.com/grafana/plugin-ci-workflows/commit/a9225f68c5a91590588c696751e8985673a9c9e4))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.2 ([#1297](https://github.com/grafana/plugin-ci-workflows/issues/1297)) ([63c3aee](https://github.com/grafana/plugin-ci-workflows/commit/63c3aee0c02c295ebfaf5d4f4d8e77a1c6a097f2))
* **deps:** update anthropics/claude-code-action action to v1.0.268 ([#1298](https://github.com/grafana/plugin-ci-workflows/issues/1298)) ([6bc3192](https://github.com/grafana/plugin-ci-workflows/commit/6bc31926d5ff8bec7f5897216cc2c0cba1e58efc))
* **deps:** update anthropics/claude-code-action action to v1.0.269 ([#1312](https://github.com/grafana/plugin-ci-workflows/issues/1312)) ([6788b42](https://github.com/grafana/plugin-ci-workflows/commit/6788b429ee28b353366c4472fe26619b254f48dd))
* **deps:** update dependency @grafana/plugin-docs-cli to v0.14.0 ([#1310](https://github.com/grafana/plugin-ci-workflows/issues/1310)) ([2b8195d](https://github.com/grafana/plugin-ci-workflows/commit/2b8195da0735149ec22c16878e808006ab55919c))
* **deps:** update dependency act to v0.2.97 ([#1299](https://github.com/grafana/plugin-ci-workflows/issues/1299)) ([ce35447](https://github.com/grafana/plugin-ci-workflows/commit/ce35447773f955eb073a6d6442a9b86a5d0eebb5))
* **deps:** update dependency cspell to v10.4.1 ([#1313](https://github.com/grafana/plugin-ci-workflows/issues/1313)) ([0d11044](https://github.com/grafana/plugin-ci-workflows/commit/0d11044974083e06753a87d8e697f590b8311e5c))
* **deps:** update dependency eslint-plugin-jsdoc to v65.4.4 ([#1301](https://github.com/grafana/plugin-ci-workflows/issues/1301)) ([839e2b5](https://github.com/grafana/plugin-ci-workflows/commit/839e2b5eabe3bb2870f3e95c8d5c600437e633ea))
* **deps:** update dependency eslint-plugin-jsdoc to v65.4.5 ([#1314](https://github.com/grafana/plugin-ci-workflows/issues/1314)) ([fa9f677](https://github.com/grafana/plugin-ci-workflows/commit/fa9f6777675549dba0870988d84ea4a47f9caab3))
* **deps:** update dependency glob to v14.0.4 ([#1302](https://github.com/grafana/plugin-ci-workflows/issues/1302)) ([5dfecb2](https://github.com/grafana/plugin-ci-workflows/commit/5dfecb27342ede707d22de424f0c43e77fbe713f))
* **deps:** update dependency semver to v7.8.6 ([#1303](https://github.com/grafana/plugin-ci-workflows/issues/1303)) ([481eb92](https://github.com/grafana/plugin-ci-workflows/commit/481eb922d68568f61e18a06b811967c607cfa0f7))
* **deps:** update dependency trufflehog to v3.99.8 ([#1304](https://github.com/grafana/plugin-ci-workflows/issues/1304)) ([8dbb9b0](https://github.com/grafana/plugin-ci-workflows/commit/8dbb9b051915cc05ec40ddf7923a9eafb96565c1))
* **deps:** update npm to v12.2.2 ([#1305](https://github.com/grafana/plugin-ci-workflows/issues/1305)) ([22329b5](https://github.com/grafana/plugin-ci-workflows/commit/22329b5609dc75dc2b21c539a16e797a6a51f2fc))
* **deps:** update pnpm/action-setup action to v6.1.1 ([#1307](https://github.com/grafana/plugin-ci-workflows/issues/1307)) ([e10aca9](https://github.com/grafana/plugin-ci-workflows/commit/e10aca99197a12abff045a26293d93d2c75d3663))
* **deps:** update softprops/action-gh-release action to v3.0.4 ([#1308](https://github.com/grafana/plugin-ci-workflows/issues/1308)) ([115ea61](https://github.com/grafana/plugin-ci-workflows/commit/115ea6171059fd75869501ab11ec89d6490ff72c))
* **deps:** update step-security/harden-runner action to v2.22.4 ([#1315](https://github.com/grafana/plugin-ci-workflows/issues/1315)) ([5897dca](https://github.com/grafana/plugin-ci-workflows/commit/5897dca6cd081e07aaa91cf492ae88c1e13afb79))
* **deps:** update swc monorepo ([#1309](https://github.com/grafana/plugin-ci-workflows/issues/1309)) ([e046956](https://github.com/grafana/plugin-ci-workflows/commit/e0469560fd3670727fb1748b7659b5ffb153ef83))

## [12.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v12.0.1...ci-cd-workflows/v12.1.0) (2026-11-06)


### 🎉 Features

* **ci:** add a test-and-build runner input and inputs to skip frontend checks ([#1272](https://github.com/grafana/plugin-ci-workflows/issues/1272)) ([f3cbe35](https://github.com/grafana/plugin-ci-workflows/commit/f3cbe35993d71019399a37a7ff78444e6323eb9d))
* **ci:** add inputs to skip backend lint and tests ([#1291](https://github.com/grafana/plugin-ci-workflows/issues/1291)) ([ad37d07](https://github.com/grafana/plugin-ci-workflows/commit/ad37d079548052a8b18e2c3c007ce0b11cdbda02))
* **ci:** validate the built catalog docs ([#1213](https://github.com/grafana/plugin-ci-workflows/issues/1213)) ([37d9ec3](https://github.com/grafana/plugin-ci-workflows/commit/37d9ec3a3ebda8828db18b0949beed307b06df3c))


### 🐛 Bug Fixes

* **ci:** trust databases-frontend-ci-bot so its sync PRs get Playwright secrets ([#1211](https://github.com/grafana/plugin-ci-workflows/issues/1211)) ([34504ce](https://github.com/grafana/plugin-ci-workflows/commit/34504ce7759260931b741aab6905ca3f0b6753a4))
* **ci:** trust renovate-auto-merger so its merge pushes sign the plugin ([#1240](https://github.com/grafana/plugin-ci-workflows/issues/1240)) ([ede33f9](https://github.com/grafana/plugin-ci-workflows/commit/ede33f9c444974f4f08349afbeffe99b1dc9c067))
* **security/low/tests/simple-frontend-pnpm:** update dependency serialize-javascript to &gt;=7.1.3 [security] ([#1214](https://github.com/grafana/plugin-ci-workflows/issues/1214)) ([a0486b6](https://github.com/grafana/plugin-ci-workflows/commit/a0486b6390e0ade76f4e403116f8e0e998b5b1ed))
* **security/low/tests/simple-frontend-yarn:** update dependency serialize-javascript to v7.1.3 [security] ([#1215](https://github.com/grafana/plugin-ci-workflows/issues/1215)) ([0fedff6](https://github.com/grafana/plugin-ci-workflows/commit/0fedff696caed940fd80d7c3b5bed2fdedbbd24c))
* **security/low/tests/simple-frontend-yarn:** update dependency serialize-javascript to v7.1.4 [security] ([#1225](https://github.com/grafana/plugin-ci-workflows/issues/1225)) ([4aac33c](https://github.com/grafana/plugin-ci-workflows/commit/4aac33c95ed8d99feb62edcffaaf594b0a13207a))
* **security/medium/tests/simple-frontend-yarn:** update dependency glob to v14 [security] ([#1248](https://github.com/grafana/plugin-ci-workflows/issues/1248)) ([054379c](https://github.com/grafana/plugin-ci-workflows/commit/054379c88b4fa0c7f83a69a6f6902c1babb10c10))
* **security/unknown/tests/simple-backend:** update module golang.org/x/net to v0.62.0 [security] ([#1235](https://github.com/grafana/plugin-ci-workflows/issues/1235)) ([62a8eb7](https://github.com/grafana/plugin-ci-workflows/commit/62a8eb7b52408eaaa4fe7a32a67d347126a3d3a0))
* **setup:** key the pnpm store cache on the detected lockfile ([#1260](https://github.com/grafana/plugin-ci-workflows/issues/1260)) ([c89ee58](https://github.com/grafana/plugin-ci-workflows/commit/c89ee58537dd81612b528c81e4e6271ff61f61fa))


### ⚡ Performance Improvements

* **package:** build the os/arch packages in parallel ([#1271](https://github.com/grafana/plugin-ci-workflows/issues/1271)) ([25bffc5](https://github.com/grafana/plugin-ci-workflows/commit/25bffc5422619eb92c8e46375f101749c4a1b32f))


### 🔧 Chores

* **deps:** lock file maintenance ([#1199](https://github.com/grafana/plugin-ci-workflows/issues/1199)) ([3fa1dc9](https://github.com/grafana/plugin-ci-workflows/commit/3fa1dc901682ecde4a1ea4d2c812039e2198a522))
* **deps:** lock file maintenance ([#1207](https://github.com/grafana/plugin-ci-workflows/issues/1207)) ([bc62124](https://github.com/grafana/plugin-ci-workflows/commit/bc621242faaf512fd2f1ed5001cd66086e7324d4))
* **deps:** lock file maintenance ([#1212](https://github.com/grafana/plugin-ci-workflows/issues/1212)) ([2ff9e20](https://github.com/grafana/plugin-ci-workflows/commit/2ff9e20fe9fcdd2eb1ac8e5a3f8abc59b060570e))
* **deps:** lock file maintenance ([#1217](https://github.com/grafana/plugin-ci-workflows/issues/1217)) ([0b38012](https://github.com/grafana/plugin-ci-workflows/commit/0b380121e2962b0cc1ddf0eba15c5dd18698e9d5))
* **deps:** lock file maintenance ([#1236](https://github.com/grafana/plugin-ci-workflows/issues/1236)) ([3299bdb](https://github.com/grafana/plugin-ci-workflows/commit/3299bdb95c0168aa235ffef17ed37e6caeab491b))
* **deps:** lock file maintenance ([#1239](https://github.com/grafana/plugin-ci-workflows/issues/1239)) ([c0c15dd](https://github.com/grafana/plugin-ci-workflows/commit/c0c15dd3319ccbe122cc511ab3e41ab0331faa96))
* **deps:** lock file maintenance ([#1242](https://github.com/grafana/plugin-ci-workflows/issues/1242)) ([61d36be](https://github.com/grafana/plugin-ci-workflows/commit/61d36be59f4a0a35eb0ea41307201bd57041f76b))
* **deps:** lock file maintenance ([#1244](https://github.com/grafana/plugin-ci-workflows/issues/1244)) ([27cecaf](https://github.com/grafana/plugin-ci-workflows/commit/27cecafadab443e59b6cccb42c788bffe4766db2))
* **deps:** lock file maintenance ([#1245](https://github.com/grafana/plugin-ci-workflows/issues/1245)) ([1dd34d3](https://github.com/grafana/plugin-ci-workflows/commit/1dd34d30d5873d8cb1014f20b3d04b2862df17d4))
* **deps:** lock file maintenance ([#1251](https://github.com/grafana/plugin-ci-workflows/issues/1251)) ([fbbd87b](https://github.com/grafana/plugin-ci-workflows/commit/fbbd87b854b03262ca5f2623de105132d3722148))
* **deps:** lock file maintenance ([#1255](https://github.com/grafana/plugin-ci-workflows/issues/1255)) ([b7527b7](https://github.com/grafana/plugin-ci-workflows/commit/b7527b70240339aacf45700fe29025b0c8d15a33))
* **deps:** lock file maintenance ([#1262](https://github.com/grafana/plugin-ci-workflows/issues/1262)) ([aac1498](https://github.com/grafana/plugin-ci-workflows/commit/aac14981073bd25d906dfcef02f06d2bae46594b))
* **deps:** lock file maintenance ([#1266](https://github.com/grafana/plugin-ci-workflows/issues/1266)) ([438940c](https://github.com/grafana/plugin-ci-workflows/commit/438940c502885f31afebc2c054970a744a6623b1))
* **deps:** lock file maintenance ([#1279](https://github.com/grafana/plugin-ci-workflows/issues/1279)) ([c3f8845](https://github.com/grafana/plugin-ci-workflows/commit/c3f884526d24c74044981f87ef42c8482e3e5661))
* **deps:** lock file maintenance ([#1283](https://github.com/grafana/plugin-ci-workflows/issues/1283)) ([eb778eb](https://github.com/grafana/plugin-ci-workflows/commit/eb778eb3e7fa230230ab0bcfc21f82ff38ca4ed1))
* **deps:** lock file maintenance ([#1288](https://github.com/grafana/plugin-ci-workflows/issues/1288)) ([9b3e812](https://github.com/grafana/plugin-ci-workflows/commit/9b3e812af04d7e643ec707e60a7af3901e9b536a))
* **deps:** update anthropics/claude-code-action action to v1.0.253 ([#1208](https://github.com/grafana/plugin-ci-workflows/issues/1208)) ([c3c3de8](https://github.com/grafana/plugin-ci-workflows/commit/c3c3de80dc4a728a840ae0fa60a8af8e59408fe6))
* **deps:** update anthropics/claude-code-action action to v1.0.259 ([#1219](https://github.com/grafana/plugin-ci-workflows/issues/1219)) ([5d92c8f](https://github.com/grafana/plugin-ci-workflows/commit/5d92c8f09b3316ad01aba906f1a800f7c19494ae))
* **deps:** update anthropics/claude-code-action action to v1.0.261 ([#1227](https://github.com/grafana/plugin-ci-workflows/issues/1227)) ([b5358cb](https://github.com/grafana/plugin-ci-workflows/commit/b5358cb2a2a3f5199c710f0cc616cb5aeb62d56e))
* **deps:** update anthropics/claude-code-action action to v1.0.262 ([#1237](https://github.com/grafana/plugin-ci-workflows/issues/1237)) ([c951890](https://github.com/grafana/plugin-ci-workflows/commit/c9518904b96cc20897830c4e233fb985e945ad0a))
* **deps:** update anthropics/claude-code-action action to v1.0.265 ([#1254](https://github.com/grafana/plugin-ci-workflows/issues/1254)) ([99b8bcc](https://github.com/grafana/plugin-ci-workflows/commit/99b8bcc5c5edec773ccef2a8415617b31a198b8d))
* **deps:** update anthropics/claude-code-action action to v1.0.266 ([#1263](https://github.com/grafana/plugin-ci-workflows/issues/1263)) ([c392df4](https://github.com/grafana/plugin-ci-workflows/commit/c392df4917ca9fd6649d7e69ad3a3aa9f10dcf39))
* **deps:** update dependency @grafana/plugin-docs-cli to v0.13.0 ([#1230](https://github.com/grafana/plugin-ci-workflows/issues/1230)) ([62cf230](https://github.com/grafana/plugin-ci-workflows/commit/62cf230e27ffc02552bcd269edd72e40182a4893))
* **deps:** update dependency @grafana/plugin-docs-cli to v0.13.1 ([#1290](https://github.com/grafana/plugin-ci-workflows/issues/1290)) ([456374e](https://github.com/grafana/plugin-ci-workflows/commit/456374ee8439b26221ac3558b19185c8f4ccf334))
* **deps:** update dependency @grafana/plugin-e2e to v3.15.3 ([#1220](https://github.com/grafana/plugin-ci-workflows/issues/1220)) ([752c7b0](https://github.com/grafana/plugin-ci-workflows/commit/752c7b0419e68743723cd22d607f5b7ea519a694))
* **deps:** update dependency @grafana/plugin-e2e to v3.15.4 ([#1256](https://github.com/grafana/plugin-ci-workflows/issues/1256)) ([04cccd5](https://github.com/grafana/plugin-ci-workflows/commit/04cccd57951a33bc13ec26accd2cfa6467bf4147))
* **deps:** update dependency @swc/core to v1.16.20 ([#1221](https://github.com/grafana/plugin-ci-workflows/issues/1221)) ([9220a51](https://github.com/grafana/plugin-ci-workflows/commit/9220a5185427b576608c49efad9be5e72ed42968))
* **deps:** update dependency @swc/core to v1.16.21 ([#1264](https://github.com/grafana/plugin-ci-workflows/issues/1264)) ([80e3a0b](https://github.com/grafana/plugin-ci-workflows/commit/80e3a0b4160c41a531209d5f066d36e8780b521c))
* **deps:** update dependency @types/node to v26 ([#1238](https://github.com/grafana/plugin-ci-workflows/issues/1238)) ([564e0fc](https://github.com/grafana/plugin-ci-workflows/commit/564e0fce1e039e057930f7fca4f837971b11bdef))
* **deps:** update dependency act to v0.2.92 ([#1257](https://github.com/grafana/plugin-ci-workflows/issues/1257)) ([bed81d3](https://github.com/grafana/plugin-ci-workflows/commit/bed81d337611d2ed3c75a95c081830e66ecb00a7))
* **deps:** update dependency act to v0.2.94 ([#1280](https://github.com/grafana/plugin-ci-workflows/issues/1280)) ([f5fb73c](https://github.com/grafana/plugin-ci-workflows/commit/f5fb73cc4e3472391e2e79fe4697a1a65c80859b))
* **deps:** update dependency cspell to v10 ([#1196](https://github.com/grafana/plugin-ci-workflows/issues/1196)) ([02d67b5](https://github.com/grafana/plugin-ci-workflows/commit/02d67b53140540ad048f4192dabe0b533cb5c250))
* **deps:** update dependency eslint-plugin-jsdoc to v65.3.12 ([#1209](https://github.com/grafana/plugin-ci-workflows/issues/1209)) ([6f20fa6](https://github.com/grafana/plugin-ci-workflows/commit/6f20fa64e1b99e16b1ebbee523057f962cc3e39f))
* **deps:** update dependency glob to v14.0.3 ([#1267](https://github.com/grafana/plugin-ci-workflows/issues/1267)) ([2840cd8](https://github.com/grafana/plugin-ci-workflows/commit/2840cd8d4b7a881296606d3a99e13e8fce45f32f))
* **deps:** update dependency sass to v1.106.1 ([#1231](https://github.com/grafana/plugin-ci-workflows/issues/1231)) ([b71029f](https://github.com/grafana/plugin-ci-workflows/commit/b71029f0c233b2a948e4a3a2213a4bbb791ce398))
* **deps:** update dependency sass to v1.107.1 ([#1270](https://github.com/grafana/plugin-ci-workflows/issues/1270)) ([3a2a597](https://github.com/grafana/plugin-ci-workflows/commit/3a2a597a56bdefde5a4fc0affd3b7a8f0f73d045))
* **deps:** update dependency sass-loader to v17.1.0 ([#1273](https://github.com/grafana/plugin-ci-workflows/issues/1273)) ([e6c608e](https://github.com/grafana/plugin-ci-workflows/commit/e6c608edf092bdc93fe41b6524665e668c5a34d6))
* **deps:** update dependency trufflehog to v3.99.4 ([#1222](https://github.com/grafana/plugin-ci-workflows/issues/1222)) ([95a0559](https://github.com/grafana/plugin-ci-workflows/commit/95a0559669f1e83858bece215391045b6c17e070))
* **deps:** update dependency trufflehog to v3.99.7 ([#1228](https://github.com/grafana/plugin-ci-workflows/issues/1228)) ([518a072](https://github.com/grafana/plugin-ci-workflows/commit/518a072a3da0b30f436f1acadd03cfd924e525e3))
* **deps:** update dependency webpack to v5.112.1 ([#1223](https://github.com/grafana/plugin-ci-workflows/issues/1223)) ([61dc277](https://github.com/grafana/plugin-ci-workflows/commit/61dc2776dc63e32b13ae59800eaa2326c4e8fe8e))
* **deps:** update dependency webpack-cli to v7.3.1 ([#1274](https://github.com/grafana/plugin-ci-workflows/issues/1274)) ([71837fd](https://github.com/grafana/plugin-ci-workflows/commit/71837fd462c7c71366fa3a620c8c9814ded15da2))
* **deps:** update eslint config ([#1232](https://github.com/grafana/plugin-ci-workflows/issues/1232)) ([92229c4](https://github.com/grafana/plugin-ci-workflows/commit/92229c457d6fca40ee9333ca1f347f25b7b35b61))
* **deps:** update eslint config to v8.72.1 ([#1259](https://github.com/grafana/plugin-ci-workflows/issues/1259)) ([8599a46](https://github.com/grafana/plugin-ci-workflows/commit/8599a4642a9d4a2d302efaeaf6562fc76d4ac1bd))
* **deps:** update google.golang.org/genproto/googleapis/api digest to 2ffab32 ([#1252](https://github.com/grafana/plugin-ci-workflows/issues/1252)) ([23027de](https://github.com/grafana/plugin-ci-workflows/commit/23027dee04d641db5714243369abe14b60d336d2))
* **deps:** update google.golang.org/genproto/googleapis/api digest to ce908d2 ([#1218](https://github.com/grafana/plugin-ci-workflows/issues/1218)) ([2f4a5e9](https://github.com/grafana/plugin-ci-workflows/commit/2f4a5e9588a1b4ba449a93295151d1c00d730789))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 2ffab32 ([#1253](https://github.com/grafana/plugin-ci-workflows/issues/1253)) ([2ecbfcb](https://github.com/grafana/plugin-ci-workflows/commit/2ecbfcb161ec6dd81e87bc68161bd541102fadec))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 4341edf ([#1171](https://github.com/grafana/plugin-ci-workflows/issues/1171)) ([6906056](https://github.com/grafana/plugin-ci-workflows/commit/69060568965f7eba74dfee74a47bdaad7c855b37))
* **deps:** update jest monorepo to v30 ([#1202](https://github.com/grafana/plugin-ci-workflows/issues/1202)) ([f53fe4a](https://github.com/grafana/plugin-ci-workflows/commit/f53fe4aaefb7371854b22348a93fca1d5c4ac31c))
* **deps:** update mikepenz/action-junit-report action to v6.6.2 ([#1268](https://github.com/grafana/plugin-ci-workflows/issues/1268)) ([c896e78](https://github.com/grafana/plugin-ci-workflows/commit/c896e788897bb7982d6efc7518de42f9ca11a2ad))
* **deps:** update module github.com/goccy/go-json to v0.12.0 ([#1275](https://github.com/grafana/plugin-ci-workflows/issues/1275)) ([ccb9013](https://github.com/grafana/plugin-ci-workflows/commit/ccb90131b74066a3782f4b5a259cc650202da61e))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.298.0 ([#1243](https://github.com/grafana/plugin-ci-workflows/issues/1243)) ([f8df26d](https://github.com/grafana/plugin-ci-workflows/commit/f8df26dcb43d3fc740d49fa26f1b45ab65425e8b))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.33.0 ([#1276](https://github.com/grafana/plugin-ci-workflows/issues/1276)) ([59e8074](https://github.com/grafana/plugin-ci-workflows/commit/59e80745ae0d620d4666f4f3ed0e21923e3c8daa))
* **deps:** update module github.com/klauspost/cpuid/v2 to v2.4.2 ([#1284](https://github.com/grafana/plugin-ci-workflows/issues/1284)) ([c144b7f](https://github.com/grafana/plugin-ci-workflows/commit/c144b7faf6f354611ba0d97932a24127798aaa68))
* **deps:** update module github.com/pandatix/go-abnf to v0.5.5 ([#1281](https://github.com/grafana/plugin-ci-workflows/issues/1281)) ([de6dd86](https://github.com/grafana/plugin-ci-workflows/commit/de6dd8620b8d2c7e4f67232b56b50015b1504e0e))
* **deps:** update module github.com/prometheus/common to v0.73.1 ([#1277](https://github.com/grafana/plugin-ci-workflows/issues/1277)) ([367489c](https://github.com/grafana/plugin-ci-workflows/commit/367489ca6e5f48afbfb6037c037a18fcf8f8ccab))
* **deps:** update module github.com/prometheus/procfs to v0.23.0 ([#1233](https://github.com/grafana/plugin-ci-workflows/issues/1233)) ([2727459](https://github.com/grafana/plugin-ci-workflows/commit/27274594e8f0e2c82160b02b7abcfcd3a1650747))
* **deps:** update module go.yaml.in/yaml/v3 to v3.0.6 ([#1265](https://github.com/grafana/plugin-ci-workflows/issues/1265)) ([86335c6](https://github.com/grafana/plugin-ci-workflows/commit/86335c64f449f356dcc4fbf273c9e5a42fc069cf))
* **deps:** update module google.golang.org/grpc to v1.85.0 ([#1282](https://github.com/grafana/plugin-ci-workflows/issues/1282)) ([824254e](https://github.com/grafana/plugin-ci-workflows/commit/824254ed18ab0dfe934d77b26a58622365d77f0e))
* **deps:** update npm to v12.2.1 ([#1210](https://github.com/grafana/plugin-ci-workflows/issues/1210)) ([1ed73a6](https://github.com/grafana/plugin-ci-workflows/commit/1ed73a6139eb7fca88ab681c39366a217c308ce0))
* **deps:** update pnpm to v12 ([#1205](https://github.com/grafana/plugin-ci-workflows/issues/1205)) ([1e116fb](https://github.com/grafana/plugin-ci-workflows/commit/1e116fbf4ee7856d921822def10044363bbbc8ae))
* **deps:** update pnpm to v12.15.0 ([#1234](https://github.com/grafana/plugin-ci-workflows/issues/1234)) ([0fed92d](https://github.com/grafana/plugin-ci-workflows/commit/0fed92d7b49c70be42fcf86003db8fc6d407c485))
* **deps:** update pnpm to v12.16.1 ([#1285](https://github.com/grafana/plugin-ci-workflows/issues/1285)) ([e2a0324](https://github.com/grafana/plugin-ci-workflows/commit/e2a032403b82d07a50f8694de2eb828bbdd076f0))
* **deps:** update step-security/harden-runner action to v2.22.2 ([#1229](https://github.com/grafana/plugin-ci-workflows/issues/1229)) ([9487128](https://github.com/grafana/plugin-ci-workflows/commit/948712815c1f69f4c7161095c0f4f901dc7e4117))
* **deps:** update step-security/harden-runner action to v2.22.3 ([#1269](https://github.com/grafana/plugin-ci-workflows/issues/1269)) ([12ae2ad](https://github.com/grafana/plugin-ci-workflows/commit/12ae2ad70d8fa8e2dc5f7fa4f9066552f858738f))
* **deps:** update testing-library monorepo ([#1206](https://github.com/grafana/plugin-ci-workflows/issues/1206)) ([18a4c94](https://github.com/grafana/plugin-ci-workflows/commit/18a4c94c556d43f18a2d2595e3894ba824c3afe8))

## [12.0.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v12.0.0...ci-cd-workflows/v12.0.1) (2026-10-21)


### 🔧 Chores

* **deps:** bump default Go version and Go examples version to 1.27.3 ([#1198](https://github.com/grafana/plugin-ci-workflows/issues/1198)) ([c5f19d3](https://github.com/grafana/plugin-ci-workflows/commit/c5f19d30e8487b6b4283484a81734bc05c27e6f2))
* **deps:** lock file maintenance ([#1182](https://github.com/grafana/plugin-ci-workflows/issues/1182)) ([54cfeca](https://github.com/grafana/plugin-ci-workflows/commit/54cfecaba241ce3124e2ca0ac0df229e7af19350))
* **deps:** lock file maintenance ([#1188](https://github.com/grafana/plugin-ci-workflows/issues/1188)) ([876facf](https://github.com/grafana/plugin-ci-workflows/commit/876facf6c2fd53b6bacde12d93253ca1a7c36b3e))
* **deps:** update dependency @grafana/plugin-docs-cli to v0.8.0 ([#1185](https://github.com/grafana/plugin-ci-workflows/issues/1185)) ([554cb2f](https://github.com/grafana/plugin-ci-workflows/commit/554cb2f5f58fcfd6850780302a7ca51ad8e3ee55))
* **deps:** update dependency eslint-plugin-jsdoc to v65 ([#1197](https://github.com/grafana/plugin-ci-workflows/issues/1197)) ([88408ac](https://github.com/grafana/plugin-ci-workflows/commit/88408ace3a73a4616c6414003c9574765225d065))
* **deps:** update dependency golangci-lint to v2.15.0 ([#1186](https://github.com/grafana/plugin-ci-workflows/issues/1186)) ([eca0de1](https://github.com/grafana/plugin-ci-workflows/commit/eca0de1646a01e08ca739237dc77fd82a80aefa5))
* **deps:** update dependency webpack to v5.112.0 ([#1189](https://github.com/grafana/plugin-ci-workflows/issues/1189)) ([3a0251c](https://github.com/grafana/plugin-ci-workflows/commit/3a0251c54f1416b7055b3bfb4d60caee331a371e))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.32.0 ([#1191](https://github.com/grafana/plugin-ci-workflows/issues/1191)) ([14b9284](https://github.com/grafana/plugin-ci-workflows/commit/14b9284304072303a474597e542664a5863aa73f))
* **deps:** update module github.com/klauspost/cpuid/v2 to v2.4.1 ([#1183](https://github.com/grafana/plugin-ci-workflows/issues/1183)) ([fbabc08](https://github.com/grafana/plugin-ci-workflows/commit/fbabc085cc928c3d7ec3ed08a9dcde68b21fb51d))
* **deps:** update module github.com/prometheus/common to v0.72.1 ([#1184](https://github.com/grafana/plugin-ci-workflows/issues/1184)) ([afd1622](https://github.com/grafana/plugin-ci-workflows/commit/afd1622a43751f640a13235c514355d2e328d10c))
* **deps:** update module golang.org/x/mod to v0.42.0 ([#1192](https://github.com/grafana/plugin-ci-workflows/issues/1192)) ([88539cb](https://github.com/grafana/plugin-ci-workflows/commit/88539cb9b1f604f9d5cb50e7d5df4ab75ecbe74d))
* **deps:** update module golang.org/x/text to v0.43.0 ([#1193](https://github.com/grafana/plugin-ci-workflows/issues/1193)) ([904913b](https://github.com/grafana/plugin-ci-workflows/commit/904913bd10196e22fae913ab5bfdcc51537637a3))
* **deps:** update pnpm to v11.28.6 ([#1194](https://github.com/grafana/plugin-ci-workflows/issues/1194)) ([3679ebc](https://github.com/grafana/plugin-ci-workflows/commit/3679ebc4fa6d45d20b5a3e506225ccd6dd9bb42e))
* **deps:** update step-security/harden-runner action to v2.22.1 ([#1195](https://github.com/grafana/plugin-ci-workflows/issues/1195)) ([bdbe048](https://github.com/grafana/plugin-ci-workflows/commit/bdbe048e12158bb4d1a6ccfb3c1c8ec056dafd9d))

## [12.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v11.3.0...ci-cd-workflows/v12.0.0) (2026-10-20)


### ⚠ BREAKING CHANGES

* **security:** disable all caching in cd and other caching improvements ([#1122](https://github.com/grafana/plugin-ci-workflows/issues/1122))

### 🎉 Features

* **ci:** validate and build catalog docs when docsPath is set ([#1119](https://github.com/grafana/plugin-ci-workflows/issues/1119)) ([e63b9f4](https://github.com/grafana/plugin-ci-workflows/commit/e63b9f467a5fdbf8284d807772485a14c8ca9c82))
* **playwright:** add limit input to e2e-version ([#1106](https://github.com/grafana/plugin-ci-workflows/issues/1106)) ([6b55834](https://github.com/grafana/plugin-ci-workflows/commit/6b558345bb1c9f946c506f7773ae0b4d9ad0bf51))


### 🐛 Bug Fixes

* **cd:** fail check-artifacts when a ZIP fails validation ([#1174](https://github.com/grafana/plugin-ci-workflows/issues/1174)) ([26871c7](https://github.com/grafana/plugin-ci-workflows/commit/26871c7f01360f27a15c1d5b00a65124012f6053))
* **ci:** trust github-merge-queue so queued merges can sign ([#1108](https://github.com/grafana/plugin-ci-workflows/issues/1108)) ([dc76ce3](https://github.com/grafana/plugin-ci-workflows/commit/dc76ce36bded9888548ea36017cd0dd1f03a6e74))
* **security/unknown/tests/simple-backend:** update module golang.org/x/net to v0.60.0 [security] ([#1120](https://github.com/grafana/plugin-ci-workflows/issues/1120)) ([f581cce](https://github.com/grafana/plugin-ci-workflows/commit/f581cce8b7b81982c61feb5ae5f3c74dab31de2a))
* **security:** disable all caching in cd and other caching improvements ([#1122](https://github.com/grafana/plugin-ci-workflows/issues/1122)) ([dbb7d31](https://github.com/grafana/plugin-ci-workflows/commit/dbb7d31e0808b45e3f8f59808694cf0f3deda0d5))


### 🔧 Chores

* add claude command to refresh test plugins dependencies ([#749](https://github.com/grafana/plugin-ci-workflows/issues/749)) ([ac9d075](https://github.com/grafana/plugin-ci-workflows/commit/ac9d075becb0de1a8caffd4b6e858c0da34135b5))
* adjust AGENTS.md for act testing, add Claude skill for act tests ([#870](https://github.com/grafana/plugin-ci-workflows/issues/870)) ([8409f40](https://github.com/grafana/plugin-ci-workflows/commit/8409f40eae4424c7d8866c85e4412d12d03de9b5))
* **deps:** lock file maintenance ([#1100](https://github.com/grafana/plugin-ci-workflows/issues/1100)) ([f3bf94a](https://github.com/grafana/plugin-ci-workflows/commit/f3bf94a746ac3f4253a975018616902f40e446d0))
* **deps:** lock file maintenance ([#1111](https://github.com/grafana/plugin-ci-workflows/issues/1111)) ([4f8cefe](https://github.com/grafana/plugin-ci-workflows/commit/4f8cefe01229fa6bbfd1f0cf6dc4c54c8d25b8be))
* **deps:** lock file maintenance ([#1113](https://github.com/grafana/plugin-ci-workflows/issues/1113)) ([67d8d60](https://github.com/grafana/plugin-ci-workflows/commit/67d8d60ddd33d4a3da06d0fa4db6e0a5de1e6497))
* **deps:** lock file maintenance ([#1121](https://github.com/grafana/plugin-ci-workflows/issues/1121)) ([b560185](https://github.com/grafana/plugin-ci-workflows/commit/b5601851d9c8103da1b82ea05b4a8c46c5d9e69d))
* **deps:** lock file maintenance ([#1125](https://github.com/grafana/plugin-ci-workflows/issues/1125)) ([2a41411](https://github.com/grafana/plugin-ci-workflows/commit/2a414113b8dc68bc8e07b822958dab1ff28cf093))
* **deps:** lock file maintenance ([#1133](https://github.com/grafana/plugin-ci-workflows/issues/1133)) ([7c2d0c2](https://github.com/grafana/plugin-ci-workflows/commit/7c2d0c285138805c667ac31198fc40191119de13))
* **deps:** lock file maintenance ([#1144](https://github.com/grafana/plugin-ci-workflows/issues/1144)) ([6ba1ea7](https://github.com/grafana/plugin-ci-workflows/commit/6ba1ea7e10d4c0ea6083e57ed9d5efddd188f05b))
* **deps:** lock file maintenance ([#1149](https://github.com/grafana/plugin-ci-workflows/issues/1149)) ([4794db5](https://github.com/grafana/plugin-ci-workflows/commit/4794db5f5533b6230b0f1fa986d13c929ac85c43))
* **deps:** lock file maintenance ([#1154](https://github.com/grafana/plugin-ci-workflows/issues/1154)) ([2f65765](https://github.com/grafana/plugin-ci-workflows/commit/2f6576513f8653e449a583aa7de2fd6162c9defa))
* **deps:** lock file maintenance ([#1159](https://github.com/grafana/plugin-ci-workflows/issues/1159)) ([b702ec7](https://github.com/grafana/plugin-ci-workflows/commit/b702ec77b3616119b7288fe1993ddb90c039c44d))
* **deps:** lock file maintenance ([#1165](https://github.com/grafana/plugin-ci-workflows/issues/1165)) ([791b26c](https://github.com/grafana/plugin-ci-workflows/commit/791b26cd4cc338fe19f3a57394cd408c2c88546e))
* **deps:** lock file maintenance ([#1177](https://github.com/grafana/plugin-ci-workflows/issues/1177)) ([7f1a287](https://github.com/grafana/plugin-ci-workflows/commit/7f1a287795283ceae53630ff23ba56aba43e1948))
* **deps:** update actions/download-artifact action to v8.0.2 ([#1128](https://github.com/grafana/plugin-ci-workflows/issues/1128)) ([8d27abe](https://github.com/grafana/plugin-ci-workflows/commit/8d27abe9013ef00061c02a8eeeb3e20826eaf3dc))
* **deps:** update actions/setup-node action to v7.1.0 ([#1146](https://github.com/grafana/plugin-ci-workflows/issues/1146)) ([e372a1b](https://github.com/grafana/plugin-ci-workflows/commit/e372a1b827955895532dfcd7ff80328e4ba25699))
* **deps:** update anthropics/claude-code-action action to v1.0.247 ([#1129](https://github.com/grafana/plugin-ci-workflows/issues/1129)) ([5ceeb43](https://github.com/grafana/plugin-ci-workflows/commit/5ceeb430f4a7b7a83e437a9b5c3ed08043774796))
* **deps:** update anthropics/claude-code-action action to v1.0.248 ([#1134](https://github.com/grafana/plugin-ci-workflows/issues/1134)) ([0a55e44](https://github.com/grafana/plugin-ci-workflows/commit/0a55e44cbd00b6a36d2ff79aedf9d35a355295da))
* **deps:** update anthropics/claude-code-action action to v1.0.251 ([#1172](https://github.com/grafana/plugin-ci-workflows/issues/1172)) ([57c66d1](https://github.com/grafana/plugin-ci-workflows/commit/57c66d17280369edeb6b221e7190c076adfcdb74))
* **deps:** update anthropics/claude-code-action action to v1.0.252 ([#1178](https://github.com/grafana/plugin-ci-workflows/issues/1178)) ([05aeca0](https://github.com/grafana/plugin-ci-workflows/commit/05aeca0bac855505444bc4e00923ac22d4ea9d48))
* **deps:** update dependency @grafana/plugin-e2e to v3.15.0 ([#1147](https://github.com/grafana/plugin-ci-workflows/issues/1147)) ([a3fc59d](https://github.com/grafana/plugin-ci-workflows/commit/a3fc59d1e58de72df239870510b26f82992565ba))
* **deps:** update dependency @grafana/plugin-e2e to v3.15.1 ([#1173](https://github.com/grafana/plugin-ci-workflows/issues/1173)) ([2d024f2](https://github.com/grafana/plugin-ci-workflows/commit/2d024f243e4325b03f373e1b679d8554611db7c9))
* **deps:** update dependency @playwright/test to v1.64.0 ([#1148](https://github.com/grafana/plugin-ci-workflows/issues/1148)) ([4d2e26b](https://github.com/grafana/plugin-ci-workflows/commit/4d2e26b1bc97c3695264cf39c839308ab1075db9))
* **deps:** update dependency @playwright/test to v1.64.1 ([#1175](https://github.com/grafana/plugin-ci-workflows/issues/1175)) ([dd5c9b3](https://github.com/grafana/plugin-ci-workflows/commit/dd5c9b358c42c92b86d54f055bba8e27cf3996cc))
* **deps:** update dependency @swc/core to v1.16.13 ([#1115](https://github.com/grafana/plugin-ci-workflows/issues/1115)) ([ae50d1e](https://github.com/grafana/plugin-ci-workflows/commit/ae50d1eec61abb3f156f790b0bf23e4781bdeff9))
* **deps:** update dependency @swc/core to v1.16.18 ([#1139](https://github.com/grafana/plugin-ci-workflows/issues/1139)) ([0fd6b32](https://github.com/grafana/plugin-ci-workflows/commit/0fd6b32631462c430acc21627364aaeb53f03a5c))
* **deps:** update dependency @types/node to v24.19.1 ([#1116](https://github.com/grafana/plugin-ci-workflows/issues/1116)) ([5fe1711](https://github.com/grafana/plugin-ci-workflows/commit/5fe171179535b1fb1b817a62c760d328532e9a30))
* **deps:** update dependency @types/node to v24.19.2 ([#1135](https://github.com/grafana/plugin-ci-workflows/issues/1135)) ([6df18f4](https://github.com/grafana/plugin-ci-workflows/commit/6df18f45fa98960e8bfadba648989294db783e79))
* **deps:** update dependency cspell to v6.31.3 ([#1150](https://github.com/grafana/plugin-ci-workflows/issues/1150)) ([0be69d3](https://github.com/grafana/plugin-ci-workflows/commit/0be69d3607d8d26534267fa4f235c48cc2381b1e))
* **deps:** update dependency golangci-lint to v2.14.0 ([#1117](https://github.com/grafana/plugin-ci-workflows/issues/1117)) ([b0647c5](https://github.com/grafana/plugin-ci-workflows/commit/b0647c525110e0b5b1fb6a8d0a70c00fc411036b))
* **deps:** update dependency prettier to v3.9.10 ([#1136](https://github.com/grafana/plugin-ci-workflows/issues/1136)) ([836e85c](https://github.com/grafana/plugin-ci-workflows/commit/836e85cb47dbbfff75287e47407f4d2b41c4638c))
* **deps:** update dependency sass to v1.105.1 ([#1151](https://github.com/grafana/plugin-ci-workflows/issues/1151)) ([b61ffaf](https://github.com/grafana/plugin-ci-workflows/commit/b61ffaf86c4e6342a970d3b617a418252872c437))
* **deps:** update dependency sass to v1.105.2 ([#1179](https://github.com/grafana/plugin-ci-workflows/issues/1179)) ([56485cd](https://github.com/grafana/plugin-ci-workflows/commit/56485cd6f8ecec9ea75108770c1a5da1ccadcec2))
* **deps:** update dependency trufflehog to v3.99.2 ([#1152](https://github.com/grafana/plugin-ci-workflows/issues/1152)) ([fa96a07](https://github.com/grafana/plugin-ci-workflows/commit/fa96a07cd9f10e5aac17de85d3d038221d2d0cf7))
* **deps:** update eslint config to v8.71.1 ([#1137](https://github.com/grafana/plugin-ci-workflows/issues/1137)) ([be98da1](https://github.com/grafana/plugin-ci-workflows/commit/be98da1eebcfaf2f838176d6cec07471dc5834f0))
* **deps:** update eslint config to v8.71.2 ([#1180](https://github.com/grafana/plugin-ci-workflows/issues/1180)) ([e23e6c4](https://github.com/grafana/plugin-ci-workflows/commit/e23e6c4f0b83f394c513ab170e1b31e146b19f9f))
* **deps:** update eslint-plugin-react-hooks to v7 ([#1123](https://github.com/grafana/plugin-ci-workflows/issues/1123)) ([850f468](https://github.com/grafana/plugin-ci-workflows/commit/850f468dbe5aecf79635738e80dc9c0ecee110ad))
* **deps:** update golang.org/x/exp digest to f0251eb ([#1169](https://github.com/grafana/plugin-ci-workflows/issues/1169)) ([35d6d98](https://github.com/grafana/plugin-ci-workflows/commit/35d6d9835866180c6ff40e754cdac3d4f568c384))
* **deps:** update google.golang.org/genproto/googleapis/api digest to 4341edf ([#1170](https://github.com/grafana/plugin-ci-workflows/issues/1170)) ([8a20fcf](https://github.com/grafana/plugin-ci-workflows/commit/8a20fcfeff97798a43f810f5b233bd626486e0dd))
* **deps:** update google.golang.org/genproto/googleapis/api digest to fad4113 ([#1126](https://github.com/grafana/plugin-ci-workflows/issues/1126)) ([22039ad](https://github.com/grafana/plugin-ci-workflows/commit/22039ad0b360d855775b25a332bbf822d20085cf))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to fad4113 ([#1127](https://github.com/grafana/plugin-ci-workflows/issues/1127)) ([f00f2c6](https://github.com/grafana/plugin-ci-workflows/commit/f00f2c624ef5ecda85c86df5fc8149a5e02192ac))
* **deps:** update grafana/shared-workflows/login-to-gar action to v1.0.4 ([#1138](https://github.com/grafana/plugin-ci-workflows/issues/1138)) ([bdb5d54](https://github.com/grafana/plugin-ci-workflows/commit/bdb5d54d8dadf00c0c74f2daae4225334880cfa0))
* **deps:** update mikepenz/action-junit-report action to v6.6.1 ([#1157](https://github.com/grafana/plugin-ci-workflows/issues/1157)) ([f2f25db](https://github.com/grafana/plugin-ci-workflows/commit/f2f25db1155362d6b6577b7057f1c1034ece27a1))
* **deps:** update module github.com/goccy/go-json to v0.11.2 ([#1158](https://github.com/grafana/plugin-ci-workflows/issues/1158)) ([e64a2b2](https://github.com/grafana/plugin-ci-workflows/commit/e64a2b26d4d7b9c88d3b2bd5d3b63f750e463f4b))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.297.0 ([#1160](https://github.com/grafana/plugin-ci-workflows/issues/1160)) ([e0e02fa](https://github.com/grafana/plugin-ci-workflows/commit/e0e02fa9100b3660ae59b332c60479f8e22f8a6c))
* **deps:** update module github.com/grafana/otel-profiling-go to v0.7.0 ([#1161](https://github.com/grafana/plugin-ci-workflows/issues/1161)) ([41dbed5](https://github.com/grafana/plugin-ci-workflows/commit/41dbed56c3cc6d066f063e7be3f778d2d3e34a4e))
* **deps:** update module github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus to v1.1.1 ([#1140](https://github.com/grafana/plugin-ci-workflows/issues/1140)) ([d0680ed](https://github.com/grafana/plugin-ci-workflows/commit/d0680ed2c4c9c6439a4539471c1cfb55e47ab055))
* **deps:** update module github.com/jaegertracing/jaeger-idl to v0.14.0 ([#1162](https://github.com/grafana/plugin-ci-workflows/issues/1162)) ([97af32e](https://github.com/grafana/plugin-ci-workflows/commit/97af32ed1034604828369238f980f400316ae43a))
* **deps:** update module github.com/klauspost/compress to v1.20.3 ([#1156](https://github.com/grafana/plugin-ci-workflows/issues/1156)) ([f45fd96](https://github.com/grafana/plugin-ci-workflows/commit/f45fd96fd5fd7cc000677fd1c8c34e3ae4e39d74))
* **deps:** update module github.com/mattn/go-colorable to v0.1.16 ([#1141](https://github.com/grafana/plugin-ci-workflows/issues/1141)) ([36ecb59](https://github.com/grafana/plugin-ci-workflows/commit/36ecb59f9352e975a840e94412f648ee5fe93582))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.31 ([#1130](https://github.com/grafana/plugin-ci-workflows/issues/1130)) ([35b3cea](https://github.com/grafana/plugin-ci-workflows/commit/35b3cea2b031fc3068da0d381132294dd12b857f))
* **deps:** update module github.com/olekukonko/ll to v0.1.9 ([#1142](https://github.com/grafana/plugin-ci-workflows/issues/1142)) ([bc482da](https://github.com/grafana/plugin-ci-workflows/commit/bc482da656c426dbe4593788f0b6b76a0b17b174))
* **deps:** update module github.com/pierrec/lz4/v4 to v4.1.33 ([#1143](https://github.com/grafana/plugin-ci-workflows/issues/1143)) ([c6e9a9e](https://github.com/grafana/plugin-ci-workflows/commit/c6e9a9e662cfe5f41e70379de91c3970a4e2c8e4))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([#1163](https://github.com/grafana/plugin-ci-workflows/issues/1163)) ([da5cf62](https://github.com/grafana/plugin-ci-workflows/commit/da5cf62c511bb1d83a1f1212519479edd660fe8d))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.11.1 ([#1145](https://github.com/grafana/plugin-ci-workflows/issues/1145)) ([da28ab4](https://github.com/grafana/plugin-ci-workflows/commit/da28ab43c48d5240c638b9155092dc6d49b98ab0))
* **deps:** update npm to v12 ([#1074](https://github.com/grafana/plugin-ci-workflows/issues/1074)) ([bdc15b9](https://github.com/grafana/plugin-ci-workflows/commit/bdc15b95cbd009418bc311a6954c194d56c4cc83))
* **deps:** update npm to v12 ([#1089](https://github.com/grafana/plugin-ci-workflows/issues/1089)) ([c99c55c](https://github.com/grafana/plugin-ci-workflows/commit/c99c55c555e39e93c8278157ca9d77ee40c7b44f))
* **deps:** update typescript-eslint monorepo to v8.70.1 ([#1104](https://github.com/grafana/plugin-ci-workflows/issues/1104)) ([429285d](https://github.com/grafana/plugin-ci-workflows/commit/429285db36530e4edd758a9fa9db8228e85142c2))
* **deps:** update yarn to v4.18.1 ([#1105](https://github.com/grafana/plugin-ci-workflows/issues/1105)) ([d8ac1fc](https://github.com/grafana/plugin-ci-workflows/commit/d8ac1fc37ea13b519d86025ad05f9908d2266d74))
* **main:** release plugins-frontend-e2e-against-stack 1.1.4 ([#842](https://github.com/grafana/plugin-ci-workflows/issues/842)) ([d47d5f2](https://github.com/grafana/plugin-ci-workflows/commit/d47d5f245d7c03d67d2ceff761b4da009cdd6383))
* **main:** release plugins-publish-publish 2.0.2 ([#508](https://github.com/grafana/plugin-ci-workflows/issues/508)) ([5ce34a4](https://github.com/grafana/plugin-ci-workflows/commit/5ce34a480194d3d1772175023f8d7d7e173982d1))

## [11.3.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v11.2.0...ci-cd-workflows/v11.3.0) (2026-09-30)


### 🎉 Features

* **cd:** pass commit timestamp to the plugins CD argo workflow ([#1080](https://github.com/grafana/plugin-ci-workflows/issues/1080)) ([0da5fdc](https://github.com/grafana/plugin-ci-workflows/commit/0da5fdc5bec63dfa6cc73f5af19c5468fb1fc4eb))


### 🐛 Bug Fixes

* **act:** fix "Checkout branch" step for forks ([#1087](https://github.com/grafana/plugin-ci-workflows/issues/1087)) ([ae917cb](https://github.com/grafana/plugin-ci-workflows/commit/ae917cb94248c4c199715021a372f747628765bd))
* **cd:** scope concurrency group per plugin-directory ([#1081](https://github.com/grafana/plugin-ci-workflows/issues/1081)) ([64a5013](https://github.com/grafana/plugin-ci-workflows/commit/64a50138b40b1b8c4e8d6923138c69549d483035))
* **tests:** stop mock servers taking ports reserved for act ([#1028](https://github.com/grafana/plugin-ci-workflows/issues/1028)) ([9cbd3f6](https://github.com/grafana/plugin-ci-workflows/commit/9cbd3f642cde56d877fcc218b5c15aea79c85fea))


### ✅ Tests

* **act:** run the internal packages in CI ([#1030](https://github.com/grafana/plugin-ci-workflows/issues/1030)) ([3348756](https://github.com/grafana/plugin-ci-workflows/commit/33487560323627b827fa29ea9bc4b2ec4111d553))


### 🔧 Chores

* **deps:** update anthropics/claude-code-action action to v1.0.223 ([#1049](https://github.com/grafana/plugin-ci-workflows/issues/1049)) ([17f5598](https://github.com/grafana/plugin-ci-workflows/commit/17f55987b860fd2dedf660322e00c3f7406968d9))
* **deps:** update anthropics/claude-code-action action to v1.0.229 ([#1059](https://github.com/grafana/plugin-ci-workflows/issues/1059)) ([c188a01](https://github.com/grafana/plugin-ci-workflows/commit/c188a0180af80a47ec8c069b122ba4f3ed89d81f))
* **deps:** update anthropics/claude-code-action action to v1.0.231 ([#1069](https://github.com/grafana/plugin-ci-workflows/issues/1069)) ([b1396f0](https://github.com/grafana/plugin-ci-workflows/commit/b1396f00028556ec9fcdf16688164b8c7554338c))
* **deps:** update anthropics/claude-code-action action to v1.0.234 ([#1092](https://github.com/grafana/plugin-ci-workflows/issues/1092)) ([e143501](https://github.com/grafana/plugin-ci-workflows/commit/e143501cfb99c6fbc3804bd07366d0c7cd263b40))
* **deps:** update anthropics/claude-code-action action to v1.0.235 ([#1095](https://github.com/grafana/plugin-ci-workflows/issues/1095)) ([6b3712a](https://github.com/grafana/plugin-ci-workflows/commit/6b3712a1b2c11dc98c77e2c5431810968a55644e))
* **deps:** update dependency @grafana/plugin-e2e to v3.12.0 ([#1031](https://github.com/grafana/plugin-ci-workflows/issues/1031)) ([a9b6408](https://github.com/grafana/plugin-ci-workflows/commit/a9b6408ab0e384fdaa93278275fad41c959e2fc7))
* **deps:** update dependency @grafana/plugin-e2e to v3.14.0 ([#1067](https://github.com/grafana/plugin-ci-workflows/issues/1067)) ([cab0d1e](https://github.com/grafana/plugin-ci-workflows/commit/cab0d1e023eb146012fef64cf273edb8f74e061c))
* **deps:** update dependency @types/node to v24.13.4 ([#1039](https://github.com/grafana/plugin-ci-workflows/issues/1039)) ([66a4295](https://github.com/grafana/plugin-ci-workflows/commit/66a42951abbe3505aec451068f848d36729e6d43))
* **deps:** update dependency @types/node to v24.13.5 ([#1060](https://github.com/grafana/plugin-ci-workflows/issues/1060)) ([8ea53c5](https://github.com/grafana/plugin-ci-workflows/commit/8ea53c5f1934f1f551512ac0f3165f24b81e6bbe))
* **deps:** update dependency @types/node to v24.13.6 ([#1070](https://github.com/grafana/plugin-ci-workflows/issues/1070)) ([90a7e66](https://github.com/grafana/plugin-ci-workflows/commit/90a7e664c2138214f2040991c00687048aa44171))
* **deps:** update dependency @types/react to v19.3.0 ([#1046](https://github.com/grafana/plugin-ci-workflows/issues/1046)) ([f303c04](https://github.com/grafana/plugin-ci-workflows/commit/f303c047cf58b1089d759669005c270c1d62c2c1))
* **deps:** update dependency eslint-plugin-jsdoc to v64 ([#1058](https://github.com/grafana/plugin-ci-workflows/issues/1058)) ([13ae6cb](https://github.com/grafana/plugin-ci-workflows/commit/13ae6cb7108002e03053c73203410ae03babc3dd))
* **deps:** update dependency eslint-plugin-jsdoc to v64.5.4 ([#1071](https://github.com/grafana/plugin-ci-workflows/issues/1071)) ([60311d4](https://github.com/grafana/plugin-ci-workflows/commit/60311d4b6350bdce7813ff250ba684da6094972d))
* **deps:** update dependency eslint-webpack-plugin to v6 ([#1075](https://github.com/grafana/plugin-ci-workflows/issues/1075)) ([7a25c3d](https://github.com/grafana/plugin-ci-workflows/commit/7a25c3d5737b05e3c7b762b455dd824c7aba7573))
* **deps:** update dependency fork-ts-checker-webpack-plugin to v9 ([#1076](https://github.com/grafana/plugin-ci-workflows/issues/1076)) ([11c01ad](https://github.com/grafana/plugin-ci-workflows/commit/11c01ad5ee6784307e6b854cee98dc6bd0fd0261))
* **deps:** update dependency glob to v13 ([#1077](https://github.com/grafana/plugin-ci-workflows/issues/1077)) ([b759f29](https://github.com/grafana/plugin-ci-workflows/commit/b759f29172897ab65983fb4d31fb43746b158f51))
* **deps:** update dependency prettier to v3 ([#1078](https://github.com/grafana/plugin-ci-workflows/issues/1078)) ([742a803](https://github.com/grafana/plugin-ci-workflows/commit/742a803a01c39e9075d786db0364d569441f2e8b))
* **deps:** update dependency prettier to v3.9.9 ([#1093](https://github.com/grafana/plugin-ci-workflows/issues/1093)) ([0e84a2b](https://github.com/grafana/plugin-ci-workflows/commit/0e84a2b0dc2f8389532a3aa3e3f61eaba524bbca))
* **deps:** update dependency sass to v1.104.1 ([#1045](https://github.com/grafana/plugin-ci-workflows/issues/1045)) ([77a1420](https://github.com/grafana/plugin-ci-workflows/commit/77a14206702fc4c1bdc79a82a852344450ea6e69))
* **deps:** update dependency sass-loader to v17 ([#1079](https://github.com/grafana/plugin-ci-workflows/issues/1079)) ([8ba7a77](https://github.com/grafana/plugin-ci-workflows/commit/8ba7a77ea4f3438e026304b19ceb1dcd7610e36a))
* **deps:** update dependency style-loader to v4 ([#1084](https://github.com/grafana/plugin-ci-workflows/issues/1084)) ([a319ce6](https://github.com/grafana/plugin-ci-workflows/commit/a319ce666745e7e23d471c184b4835f048cad3c7))
* **deps:** update dependency trufflehog to v3.97.5 ([#1062](https://github.com/grafana/plugin-ci-workflows/issues/1062)) ([9ea3ff4](https://github.com/grafana/plugin-ci-workflows/commit/9ea3ff4b5013d241d23e84e3f674892d9abf6f09))
* **deps:** update dependency trufflehog to v3.97.9 ([#1096](https://github.com/grafana/plugin-ci-workflows/issues/1096)) ([4ace4cd](https://github.com/grafana/plugin-ci-workflows/commit/4ace4cda223afb5e973bd662d91c0a6f21854f1c))
* **deps:** update dependency webpack to v5.111.0 ([#1054](https://github.com/grafana/plugin-ci-workflows/issues/1054)) ([bf206d1](https://github.com/grafana/plugin-ci-workflows/commit/bf206d161c5177823d2a68ba211227ac10c6fd2e))
* **deps:** update dependency webpack to v5.111.1 ([#1064](https://github.com/grafana/plugin-ci-workflows/issues/1064)) ([41cf468](https://github.com/grafana/plugin-ci-workflows/commit/41cf4688b5beeed68a6a16876bca8095a17392e3))
* **deps:** update dependency webpack-cli to v7 ([#1085](https://github.com/grafana/plugin-ci-workflows/issues/1085)) ([584f314](https://github.com/grafana/plugin-ci-workflows/commit/584f314401c46d0e0ed45b02f6ded7341f195205))
* **deps:** update golang.org/x/exp digest to 85c1c22 ([#1038](https://github.com/grafana/plugin-ci-workflows/issues/1038)) ([e2bb935](https://github.com/grafana/plugin-ci-workflows/commit/e2bb9350ecee62a1a9737377a649b00da170a485))
* **deps:** update google.golang.org/genproto/googleapis/api digest to b142276 ([#1090](https://github.com/grafana/plugin-ci-workflows/issues/1090)) ([81c83fc](https://github.com/grafana/plugin-ci-workflows/commit/81c83fce353f3ab8eb1b1312e2fd61a518bba34d))
* **deps:** update google.golang.org/genproto/googleapis/api digest to f61a6ca ([#1043](https://github.com/grafana/plugin-ci-workflows/issues/1043)) ([659c796](https://github.com/grafana/plugin-ci-workflows/commit/659c796babbd0ad001e5a5b890c63121a8557684))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to b142276 ([#1091](https://github.com/grafana/plugin-ci-workflows/issues/1091)) ([72cfb62](https://github.com/grafana/plugin-ci-workflows/commit/72cfb62f1a1d18c4e1f5f95c12fab68fc9212ae9))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to f61a6ca ([#1044](https://github.com/grafana/plugin-ci-workflows/issues/1044)) ([05a7439](https://github.com/grafana/plugin-ci-workflows/commit/05a74395089b54e1c4018558821b0bee189e7802))
* **deps:** update grafana/shared-workflows/create-github-app-token action to v1.0 ([#1086](https://github.com/grafana/plugin-ci-workflows/issues/1086)) ([d29e4f7](https://github.com/grafana/plugin-ci-workflows/commit/d29e4f74f644dde21b5681045c0f68035d6ecfa5))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v2.0.2 ([#1041](https://github.com/grafana/plugin-ci-workflows/issues/1041)) ([7cbd4dd](https://github.com/grafana/plugin-ci-workflows/commit/7cbd4dd09c86064076eeb6a4537a93210b2e3690))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v2.1 ([#1068](https://github.com/grafana/plugin-ci-workflows/issues/1068)) ([917ca2f](https://github.com/grafana/plugin-ci-workflows/commit/917ca2f6b6a4fbf5420d440ceacc7b75513028a9))
* **deps:** update module github.com/apache/arrow-go/v18 to v18.8.0 ([#1047](https://github.com/grafana/plugin-ci-workflows/issues/1047)) ([f4df701](https://github.com/grafana/plugin-ci-workflows/commit/f4df701344c34a5a1a2ec38f745e2613028a813d))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.296.5 ([#1063](https://github.com/grafana/plugin-ci-workflows/issues/1063)) ([a6fba8c](https://github.com/grafana/plugin-ci-workflows/commit/a6fba8c9f34617ed87579083fe4076f3b2a3fa7f))
* **deps:** update module github.com/jaegertracing/jaeger-idl to v0.12.0 ([#1051](https://github.com/grafana/plugin-ci-workflows/issues/1051)) ([a02b9eb](https://github.com/grafana/plugin-ci-workflows/commit/a02b9ebaa378a42994fa3aa7d872219946087abe))
* **deps:** update module github.com/klauspost/compress to v1.20.1 ([#1098](https://github.com/grafana/plugin-ci-workflows/issues/1098)) ([482d055](https://github.com/grafana/plugin-ci-workflows/commit/482d0557ac4697c3cfa931ad2dd7a5991e405cfb))
* **deps:** update module github.com/olekukonko/tablewriter to v1.1.5 ([#1065](https://github.com/grafana/plugin-ci-workflows/issues/1065)) ([7f82c31](https://github.com/grafana/plugin-ci-workflows/commit/7f82c31acf86b88704a7088d071c1d19ff3014de))
* **deps:** update module github.com/pierrec/lz4/v4 to v4.1.30 ([#1066](https://github.com/grafana/plugin-ci-workflows/issues/1066)) ([5605d37](https://github.com/grafana/plugin-ci-workflows/commit/5605d3755e6f7bd0f6722db1467a781e2d0e7f8e))
* **deps:** update module golang.org/x/mod to v0.41.0 ([#1032](https://github.com/grafana/plugin-ci-workflows/issues/1032)) ([a6021ba](https://github.com/grafana/plugin-ci-workflows/commit/a6021ba3d90dcda4c1dbfcdedeea6099919d3887))
* **deps:** update module golang.org/x/net to v0.59.0 ([#1052](https://github.com/grafana/plugin-ci-workflows/issues/1052)) ([1a22c9b](https://github.com/grafana/plugin-ci-workflows/commit/1a22c9befd18bad0205e0adb933185ea214b6ba0))
* **deps:** update module golang.org/x/sys to v0.48.0 ([#1033](https://github.com/grafana/plugin-ci-workflows/issues/1033)) ([327901b](https://github.com/grafana/plugin-ci-workflows/commit/327901bfe46b60bcb824545a62acfd53a0cd0f8e))
* **deps:** update module golang.org/x/text to v0.42.0 ([#1053](https://github.com/grafana/plugin-ci-workflows/issues/1053)) ([491a0f2](https://github.com/grafana/plugin-ci-workflows/commit/491a0f2a96749e4325767478496ffd066cc11108))
* **deps:** update module google.golang.org/grpc to v1.84.0 ([#1072](https://github.com/grafana/plugin-ci-workflows/issues/1072)) ([55c0343](https://github.com/grafana/plugin-ci-workflows/commit/55c03435a8d429e684786a79bdf0b2f47e25fa63))
* **deps:** update opentelemetry-go monorepo to v1.46.0 ([#1034](https://github.com/grafana/plugin-ci-workflows/issues/1034)) ([9c0d4b6](https://github.com/grafana/plugin-ci-workflows/commit/9c0d4b6cd5447c5cbbf6e036b4334c85213052ed))
* **deps:** update opentelemetry-go-contrib monorepo ([#1035](https://github.com/grafana/plugin-ci-workflows/issues/1035)) ([162d9a9](https://github.com/grafana/plugin-ci-workflows/commit/162d9a9608d75fc3494bf964fc36d7703aa0eb19))
* **deps:** update pnpm to v11.26.0 ([#1042](https://github.com/grafana/plugin-ci-workflows/issues/1042)) ([3961d25](https://github.com/grafana/plugin-ci-workflows/commit/3961d25062cfbb8d54a213a9d79b0b4509053401))
* **deps:** update pnpm to v11.27.0 ([#1055](https://github.com/grafana/plugin-ci-workflows/issues/1055)) ([e447f40](https://github.com/grafana/plugin-ci-workflows/commit/e447f40cd7effd609821c10a1ae8438cd344496c))
* **deps:** update pnpm to v11.27.1 ([#1083](https://github.com/grafana/plugin-ci-workflows/issues/1083)) ([6de17d5](https://github.com/grafana/plugin-ci-workflows/commit/6de17d57d5caca6ab30d92875ff4bd5573390ab1))
* **deps:** update pnpm/action-setup action to v6.1.0 ([#1056](https://github.com/grafana/plugin-ci-workflows/issues/1056)) ([b881a7d](https://github.com/grafana/plugin-ci-workflows/commit/b881a7d631449863a25325d040974ac2a60421ce))
* **deps:** update typescript-eslint monorepo to v8.70.0 ([#1057](https://github.com/grafana/plugin-ci-workflows/issues/1057)) ([47d19c5](https://github.com/grafana/plugin-ci-workflows/commit/47d19c5574eee6ba106e157d18b111c8de292658))
* remove unused "unreleased" section from changelog ([#1088](https://github.com/grafana/plugin-ci-workflows/issues/1088)) ([fedf627](https://github.com/grafana/plugin-ci-workflows/commit/fedf6278e35af696e0f18f0ab320dfab6feca724))

## [11.2.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v11.1.1...ci-cd-workflows/v11.2.0) (2026-09-10)


### 🎉 Features

* **playwright:** add plugin-directory input to e2e-version ([#696](https://github.com/grafana/plugin-ci-workflows/issues/696)) ([a0236b9](https://github.com/grafana/plugin-ci-workflows/commit/a0236b9d8e824f095325dd54ca5e0b1daa0cca9c))


### 🐛 Bug Fixes

* **renovate-approve:** use latestReviews so the guard works with the app token ([#995](https://github.com/grafana/plugin-ci-workflows/issues/995)) ([8f5b1d5](https://github.com/grafana/plugin-ci-workflows/commit/8f5b1d501454512c40ea7d8f7ef90817e5624eba))
* **setup:** cache the pnpm store from the plugin directory ([#1016](https://github.com/grafana/plugin-ci-workflows/issues/1016)) ([395b617](https://github.com/grafana/plugin-ci-workflows/commit/395b6174eac8ed5f0d3b69aa457ad35082ad15fd))


### 📝 Documentation

* add security reporting guidance ([#947](https://github.com/grafana/plugin-ci-workflows/issues/947)) ([411ea08](https://github.com/grafana/plugin-ci-workflows/commit/411ea0873697e0479c8a01648c0f23c7202ab773))


### 🤖 Continuous Integrations

* **renovate-approve:** flag updates renovate could not build instead of skipping them ([#1017](https://github.com/grafana/plugin-ci-workflows/issues/1017)) ([0480fc9](https://github.com/grafana/plugin-ci-workflows/commit/0480fc95e59f47dd37a5066543df25ca759a9f26))


### 🔧 Chores

* **deps:** update anthropics/claude-code-action action to v1.0.210 ([#1000](https://github.com/grafana/plugin-ci-workflows/issues/1000)) ([b116711](https://github.com/grafana/plugin-ci-workflows/commit/b116711ae9556ce8d685a62a1e96304342bc57b6))
* **deps:** update anthropics/claude-code-action action to v1.0.217 ([#1018](https://github.com/grafana/plugin-ci-workflows/issues/1018)) ([da26573](https://github.com/grafana/plugin-ci-workflows/commit/da26573b4a5befe36d4ec82338e43e193d2843f3))
* **deps:** update default Go to 1.26.8 ([#964](https://github.com/grafana/plugin-ci-workflows/issues/964)) ([89168ff](https://github.com/grafana/plugin-ci-workflows/commit/89168fff66625db3516c813751e27974a3993548))
* **deps:** update dependency @grafana/plugin-e2e to v3.11.1 ([#1001](https://github.com/grafana/plugin-ci-workflows/issues/1001)) ([8f8fd02](https://github.com/grafana/plugin-ci-workflows/commit/8f8fd0291bbf20e93a5e48e931161f3eb7390d05))
* **deps:** update dependency @playwright/test to v1.63.0 ([#1025](https://github.com/grafana/plugin-ci-workflows/issues/1025)) ([2c3e57a](https://github.com/grafana/plugin-ci-workflows/commit/2c3e57a4a7c8b29dbf91555e7138344a4a5f9d10))
* **deps:** update dependency @stylistic/eslint-plugin-ts to v4 ([#990](https://github.com/grafana/plugin-ci-workflows/issues/990)) ([d01babf](https://github.com/grafana/plugin-ci-workflows/commit/d01babfdabdb5a5b0b078c7b2f9501712f1918eb))
* **deps:** update dependency @swc/core to v1.16.2 ([#1019](https://github.com/grafana/plugin-ci-workflows/issues/1019)) ([3d74692](https://github.com/grafana/plugin-ci-workflows/commit/3d746927b0a0dad6c235d6c858ba431a1dbfabe0))
* **deps:** update dependency @types/jest to v30 ([#991](https://github.com/grafana/plugin-ci-workflows/issues/991)) ([1c6993d](https://github.com/grafana/plugin-ci-workflows/commit/1c6993d4af5e87002eb1704724436908992ccaf6))
* **deps:** update dependency @types/node to v24.13.3 ([#992](https://github.com/grafana/plugin-ci-workflows/issues/992)) ([dca89d9](https://github.com/grafana/plugin-ci-workflows/commit/dca89d9bbce81fd72b1b69cdda9e9a65f77027bc))
* **deps:** update dependency @types/react to v19.2.18 ([#1020](https://github.com/grafana/plugin-ci-workflows/issues/1020)) ([62fdab6](https://github.com/grafana/plugin-ci-workflows/commit/62fdab63506f4501b0fdfd15cf7189381049436d))
* **deps:** update dependency copy-webpack-plugin to v14 ([#993](https://github.com/grafana/plugin-ci-workflows/issues/993)) ([7b24161](https://github.com/grafana/plugin-ci-workflows/commit/7b24161dda02e82450c575b211f6f9d597a39c0b))
* **deps:** update dependency css-loader to v7 ([#998](https://github.com/grafana/plugin-ci-workflows/issues/998)) ([0cbbc3f](https://github.com/grafana/plugin-ci-workflows/commit/0cbbc3f68e0f1565b99ef38f668babd620438745))
* **deps:** update dependency eslint-config-prettier to v10 ([#999](https://github.com/grafana/plugin-ci-workflows/issues/999)) ([ec37aa9](https://github.com/grafana/plugin-ci-workflows/commit/ec37aa900687c5ee8bb009a5b8ad3408c1983cc1))
* **deps:** update dependency golangci-lint to v2.13.2 ([#1002](https://github.com/grafana/plugin-ci-workflows/issues/1002)) ([5e271fe](https://github.com/grafana/plugin-ci-workflows/commit/5e271fea6204cd1fce50874cc58aee2a733b5c0b))
* **deps:** update dependency sass to v1.104.0 ([#1026](https://github.com/grafana/plugin-ci-workflows/issues/1026)) ([6172055](https://github.com/grafana/plugin-ci-workflows/commit/61720556e4e0fc7f9221920b02edd2cb2448a697))
* **deps:** update dependency trufflehog to v3.97.1 ([#1003](https://github.com/grafana/plugin-ci-workflows/issues/1003)) ([4cbd153](https://github.com/grafana/plugin-ci-workflows/commit/4cbd153cafb9d5ce6084fbe2190547bcaa36109a))
* **deps:** update dependency trufflehog to v3.97.4 ([#1021](https://github.com/grafana/plugin-ci-workflows/issues/1021)) ([960ab3b](https://github.com/grafana/plugin-ci-workflows/commit/960ab3bdbfaecb8ae6f53f1457e1ca8213053740))
* **deps:** update dependency typescript to v5.9.3 ([#905](https://github.com/grafana/plugin-ci-workflows/issues/905)) ([08f75fb](https://github.com/grafana/plugin-ci-workflows/commit/08f75fb200e6c3db5a63eae5e13f79754204320a))
* **deps:** update dependency webpack to v5.110.2 ([#1011](https://github.com/grafana/plugin-ci-workflows/issues/1011)) ([4c7130e](https://github.com/grafana/plugin-ci-workflows/commit/4c7130ef50c9879215e87ef22e30c7fce31855f8))
* **deps:** update dependency webpack to v5.110.3 ([#1022](https://github.com/grafana/plugin-ci-workflows/issues/1022)) ([e486cdc](https://github.com/grafana/plugin-ci-workflows/commit/e486cdcc2fe22835306515bab70cbfc8c6cf9da5))
* **deps:** update golang.org/x/exp digest to e88cd73 ([#996](https://github.com/grafana/plugin-ci-workflows/issues/996)) ([cc05e04](https://github.com/grafana/plugin-ci-workflows/commit/cc05e046331337841fa4f0ab37ddef9330b05113))
* **deps:** update mikepenz/action-junit-report action to v6.5.0 ([#1013](https://github.com/grafana/plugin-ci-workflows/issues/1013)) ([3a5d26e](https://github.com/grafana/plugin-ci-workflows/commit/3a5d26e807decd01d7321c8aa7446e6b0cfc16c8))
* **deps:** update module github.com/grafana/grafana-plugin-sdk-go to v0.296.1 ([#929](https://github.com/grafana/plugin-ci-workflows/issues/929)) ([6816572](https://github.com/grafana/plugin-ci-workflows/commit/68165728d3e9c3a576e5962d1d1be90403f53d40))
* **deps:** update module github.com/grpc-ecosystem/go-grpc-middleware/v2 to v2.3.4 ([#1005](https://github.com/grafana/plugin-ci-workflows/issues/1005)) ([7095e9b](https://github.com/grafana/plugin-ci-workflows/commit/7095e9b8ea521bd6ee38503ba5ab7280e2ae16d3))
* **deps:** update module github.com/jaegertracing/jaeger-idl to v0.11.4 ([#1024](https://github.com/grafana/plugin-ci-workflows/issues/1024)) ([cfec183](https://github.com/grafana/plugin-ci-workflows/commit/cfec183fc5970ecfc741f9f27f3acd4a7dbc2bd0))
* **deps:** update module github.com/klauspost/compress to v1.20.0 ([#1027](https://github.com/grafana/plugin-ci-workflows/issues/1027)) ([80294c9](https://github.com/grafana/plugin-ci-workflows/commit/80294c990643e7501e92d22bd4957a32e140b0e4))
* **deps:** update module github.com/prometheus/client_model to v0.6.3 ([#1012](https://github.com/grafana/plugin-ci-workflows/issues/1012)) ([8ef5cb9](https://github.com/grafana/plugin-ci-workflows/commit/8ef5cb9252f8df46e78219059eebe13aa7126730))
* **deps:** update module github.com/prometheus/common to v0.71.0 ([#1014](https://github.com/grafana/plugin-ci-workflows/issues/1014)) ([f5770a3](https://github.com/grafana/plugin-ci-workflows/commit/f5770a3c0587aa18283a7968e739714088ff94aa))
* **deps:** update module github.com/prometheus/procfs to v0.22.0 ([#1015](https://github.com/grafana/plugin-ci-workflows/issues/1015)) ([fab9c08](https://github.com/grafana/plugin-ci-workflows/commit/fab9c082ff1c27e8098a873a5bba12953d439907))
* **deps:** update module google.golang.org/grpc to v1.83.2 ([#1006](https://github.com/grafana/plugin-ci-workflows/issues/1006)) ([cb1d122](https://github.com/grafana/plugin-ci-workflows/commit/cb1d122539ad73b448eb432a00cc9a9bcfb380c3))
* **deps:** update npm to v11.19.1 ([#1007](https://github.com/grafana/plugin-ci-workflows/issues/1007)) ([9a892b9](https://github.com/grafana/plugin-ci-workflows/commit/9a892b9793056c5094bd3f839c51a86800037916))
* **deps:** update pnpm to v11.24.0 ([#997](https://github.com/grafana/plugin-ci-workflows/issues/997)) ([8d10769](https://github.com/grafana/plugin-ci-workflows/commit/8d1076969af0df636174a6b46b34dae33197d120))
* **deps:** update softprops/action-gh-release action to v3.0.3 ([#1009](https://github.com/grafana/plugin-ci-workflows/issues/1009)) ([b7027b2](https://github.com/grafana/plugin-ci-workflows/commit/b7027b2b06d9d78a7b3fbb55c7831b2f9290ed57))
* **deps:** update step-security/harden-runner action to v2.21.1 ([#1010](https://github.com/grafana/plugin-ci-workflows/issues/1010)) ([6ad44d5](https://github.com/grafana/plugin-ci-workflows/commit/6ad44d5bcd6cbdea9042c1b9edec07d37c2a9fd4))

## [11.1.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v11.1.0...ci-cd-workflows/v11.1.1) (2026-08-27)


### 🐛 Bug Fixes

* **ci:** trust grafana-oss-big-tent so release-please releases can sign ([#988](https://github.com/grafana/plugin-ci-workflows/issues/988)) ([c3fc96c](https://github.com/grafana/plugin-ci-workflows/commit/c3fc96c9d41183464de3272c6b6d896718824d1d))
* **security/unknown/tests/act:** update module golang.org/x/mod to v0.40.0 [security] ([#935](https://github.com/grafana/plugin-ci-workflows/issues/935)) ([3ee6e8e](https://github.com/grafana/plugin-ci-workflows/commit/3ee6e8e79b2f96615df41dfa266a95badecfc210))


### 🔧 Chores

* **deps:** update actions/cache action to v6 ([#980](https://github.com/grafana/plugin-ci-workflows/issues/980)) ([21e2bc7](https://github.com/grafana/plugin-ci-workflows/commit/21e2bc784e761db06af01433fbb8e52c605b2055))
* **deps:** update actions/checkout action to v7 ([#981](https://github.com/grafana/plugin-ci-workflows/issues/981)) ([5787763](https://github.com/grafana/plugin-ci-workflows/commit/57877637b840adbac976b26d4845a03bbe55fdf1))
* **deps:** update actions/download-artifact action to v8 ([#984](https://github.com/grafana/plugin-ci-workflows/issues/984)) ([eee7555](https://github.com/grafana/plugin-ci-workflows/commit/eee75551279e065b2739fa2062dc9533cbc84b69))
* **deps:** update actions/setup-go action to v7 ([#985](https://github.com/grafana/plugin-ci-workflows/issues/985)) ([f2766f7](https://github.com/grafana/plugin-ci-workflows/commit/f2766f72f9f47b61ad1c3efd6ea5cd5564fdc447))
* **deps:** update actions/setup-node action to v7 ([#986](https://github.com/grafana/plugin-ci-workflows/issues/986)) ([c4128ec](https://github.com/grafana/plugin-ci-workflows/commit/c4128ecfde1cdc2238ea022210d72e0ee4e80c36))
* **deps:** update anthropics/claude-code-action action to v1.0.192 ([#939](https://github.com/grafana/plugin-ci-workflows/issues/939)) ([f9bb085](https://github.com/grafana/plugin-ci-workflows/commit/f9bb0850800657b993b1ab4699d6e16a22ba437f))
* **deps:** update anthropics/claude-code-action action to v1.0.193 ([#942](https://github.com/grafana/plugin-ci-workflows/issues/942)) ([a44cc55](https://github.com/grafana/plugin-ci-workflows/commit/a44cc55a8db2861b529ccaf3e4642332c7a1b85e))
* **deps:** update anthropics/claude-code-action action to v1.0.198 ([#968](https://github.com/grafana/plugin-ci-workflows/issues/968)) ([cfc8692](https://github.com/grafana/plugin-ci-workflows/commit/cfc869212889b884394c80b2ab94c1acb6ad3956))
* **deps:** update anthropics/claude-code-action action to v1.0.199 ([#970](https://github.com/grafana/plugin-ci-workflows/issues/970)) ([b9b00b8](https://github.com/grafana/plugin-ci-workflows/commit/b9b00b8f29c9df14f9e9d49dd64b0f5c8e9df0c7))
* **deps:** update anthropics/claude-code-action action to v1.0.201 ([#983](https://github.com/grafana/plugin-ci-workflows/issues/983)) ([b7e9289](https://github.com/grafana/plugin-ci-workflows/commit/b7e92897e6bb760c607211b8946e157b41d91d1e))
* **deps:** update dependency golangci-lint to v2.13.1 ([#973](https://github.com/grafana/plugin-ci-workflows/issues/973)) ([fdda034](https://github.com/grafana/plugin-ci-workflows/commit/fdda034ec9b5902eda0cd9645d667b55e9c2bb0b))
* **deps:** update dependency sass to v1.103.1 ([#974](https://github.com/grafana/plugin-ci-workflows/issues/974)) ([8c03c14](https://github.com/grafana/plugin-ci-workflows/commit/8c03c14d9dee39fe9dbec2288c9ac03b4570326c))
* **deps:** update dependency trufflehog to v3.97.0 ([#944](https://github.com/grafana/plugin-ci-workflows/issues/944)) ([7edd9cf](https://github.com/grafana/plugin-ci-workflows/commit/7edd9cfb5055f27454bfdd2f47efc01ab45c120f))
* **deps:** update golang.org/x/exp digest to c1d0aac ([#937](https://github.com/grafana/plugin-ci-workflows/issues/937)) ([96ed0b8](https://github.com/grafana/plugin-ci-workflows/commit/96ed0b8920fb66076244be5c0690cb785175cedc))
* **deps:** update golang.org/x/exp digest to ca53665 ([#965](https://github.com/grafana/plugin-ci-workflows/issues/965)) ([1d377ce](https://github.com/grafana/plugin-ci-workflows/commit/1d377ce12c5eec56a8c5b84fcedfbe3daac485eb))
* **deps:** update google.golang.org/genproto digest to ec0a776 ([#938](https://github.com/grafana/plugin-ci-workflows/issues/938)) ([badabc9](https://github.com/grafana/plugin-ci-workflows/commit/badabc9881266bf4ab31afe36d9be782d398b608))
* **deps:** update google.golang.org/genproto/googleapis/api digest to 08b0e42 ([#966](https://github.com/grafana/plugin-ci-workflows/issues/966)) ([72661d1](https://github.com/grafana/plugin-ci-workflows/commit/72661d1a30e88e30b172345bd222b9afe1099d6f))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 08b0e42 ([#967](https://github.com/grafana/plugin-ci-workflows/issues/967)) ([c7630db](https://github.com/grafana/plugin-ci-workflows/commit/c7630db5b8997a5863b7653c1de026f62d4a5ec6))
* **deps:** update module github.com/jaegertracing/jaeger-idl to v0.10.0 ([#941](https://github.com/grafana/plugin-ci-workflows/issues/941)) ([5107956](https://github.com/grafana/plugin-ci-workflows/commit/51079569b34356166596daa00080e7dc4f052389))
* **deps:** update module github.com/jaegertracing/jaeger-idl to v0.11.1 ([#977](https://github.com/grafana/plugin-ci-workflows/issues/977)) ([318a564](https://github.com/grafana/plugin-ci-workflows/commit/318a5643aef9298b9ddadca34bb7ccb7c37fe4cf))
* **deps:** update module github.com/oklog/run to v1.2.0 ([#945](https://github.com/grafana/plugin-ci-workflows/issues/945)) ([4420846](https://github.com/grafana/plugin-ci-workflows/commit/4420846c2b36a1f516a78120484d30bdddd9602a))
* **deps:** update module github.com/olekukonko/errors to v1.3.0 ([#946](https://github.com/grafana/plugin-ci-workflows/issues/946)) ([b6c3030](https://github.com/grafana/plugin-ci-workflows/commit/b6c30309b927750b4a514513dad8b08db95ce8dc))
* **deps:** update module github.com/pierrec/lz4/v4 to v4.1.29 ([#969](https://github.com/grafana/plugin-ci-workflows/issues/969)) ([e09f181](https://github.com/grafana/plugin-ci-workflows/commit/e09f181f0692c1a69facbbd07d3062c276f4f41b))
* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([#948](https://github.com/grafana/plugin-ci-workflows/issues/948)) ([4c12e77](https://github.com/grafana/plugin-ci-workflows/commit/4c12e77a5b68cfc25167922e64e0bfcad27b2704))
* **deps:** update module github.com/stretchr/testify to v1.12.0 ([#951](https://github.com/grafana/plugin-ci-workflows/issues/951)) ([a63bd7e](https://github.com/grafana/plugin-ci-workflows/commit/a63bd7ec9133060016fbdb1f53a1955ce9d6eeb3))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#959](https://github.com/grafana/plugin-ci-workflows/issues/959)) ([4333a0f](https://github.com/grafana/plugin-ci-workflows/commit/4333a0f5ec75d5b654dbd80a9267cef973e9e476))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.11.0 ([#952](https://github.com/grafana/plugin-ci-workflows/issues/952)) ([5421d1b](https://github.com/grafana/plugin-ci-workflows/commit/5421d1b6908e9b8a5e2f3e7339988d414f01e42f))
* **deps:** update module golang.org/x/net to v0.58.0 ([#954](https://github.com/grafana/plugin-ci-workflows/issues/954)) ([71208de](https://github.com/grafana/plugin-ci-workflows/commit/71208de8333e1d9d55c10b0f7303f08021f80fc4))
* **deps:** update module golang.org/x/text to v0.41.0 ([#955](https://github.com/grafana/plugin-ci-workflows/issues/955)) ([c788472](https://github.com/grafana/plugin-ci-workflows/commit/c7884728ae62969e1717208d62ef6fbafae64ede))
* **deps:** update module google.golang.org/grpc to v1.83.1 ([#971](https://github.com/grafana/plugin-ci-workflows/issues/971)) ([126a1b6](https://github.com/grafana/plugin-ci-workflows/commit/126a1b6703f725356369ee42ecca8b6d769e88d4))
* **deps:** update module google.golang.org/protobuf to v1.36.12 ([#940](https://github.com/grafana/plugin-ci-workflows/issues/940)) ([8580b80](https://github.com/grafana/plugin-ci-workflows/commit/8580b800abb7091de69f33409733cb134153fee2))
* **deps:** update npm to v11.19.0 ([#956](https://github.com/grafana/plugin-ci-workflows/issues/956)) ([7267252](https://github.com/grafana/plugin-ci-workflows/commit/726725277be766867271b5ebe33a038b0e0c75f8))
* **deps:** update opentelemetry-go monorepo to v1.45.0 ([#957](https://github.com/grafana/plugin-ci-workflows/issues/957)) ([0237bc3](https://github.com/grafana/plugin-ci-workflows/commit/0237bc3937bfd4d23f9ad0b1334373d957053852))
* **deps:** update opentelemetry-go-contrib monorepo ([#958](https://github.com/grafana/plugin-ci-workflows/issues/958)) ([1cc274d](https://github.com/grafana/plugin-ci-workflows/commit/1cc274d988c876c431105e798004093712f57e24))
* **deps:** update pnpm to v11.22.0 ([#960](https://github.com/grafana/plugin-ci-workflows/issues/960)) ([f59acf6](https://github.com/grafana/plugin-ci-workflows/commit/f59acf6373f07f8f6076e05527f13d863b42bc86))
* **deps:** update step-security/harden-runner action to v2.21.0 ([#961](https://github.com/grafana/plugin-ci-workflows/issues/961)) ([4d980f7](https://github.com/grafana/plugin-ci-workflows/commit/4d980f7eb7633d7b4fbcfc81501cd1477884434b))
* **deps:** update swc monorepo ([#978](https://github.com/grafana/plugin-ci-workflows/issues/978)) ([38753d8](https://github.com/grafana/plugin-ci-workflows/commit/38753d8e263c2745531c7899335681a6dbb83aed))
* **deps:** update testing-library monorepo ([#962](https://github.com/grafana/plugin-ci-workflows/issues/962)) ([33df5d2](https://github.com/grafana/plugin-ci-workflows/commit/33df5d2f0a1fa200ebee40c356584ddb9fedd764))
* **deps:** update typescript-eslint monorepo to v8.67.0 ([#963](https://github.com/grafana/plugin-ci-workflows/issues/963)) ([55984e9](https://github.com/grafana/plugin-ci-workflows/commit/55984e9d9f580acb624c7a52cd59964cd4ab69f6))
* **deps:** update yarn to v4.18.0 ([#979](https://github.com/grafana/plugin-ci-workflows/issues/979)) ([bfbc663](https://github.com/grafana/plugin-ci-workflows/commit/bfbc663b9a329e21a1acd03e4ec9fd188dbfbda3))
* **main:** release plugins-release-please 2.0.2 ([#789](https://github.com/grafana/plugin-ci-workflows/issues/789)) ([a8e0fce](https://github.com/grafana/plugin-ci-workflows/commit/a8e0fcee70d3b96eb1d244c2fdf372c166a3fa3f))

## [11.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v11.0.0...ci-cd-workflows/v11.1.0) (2026-08-13)


### 🎉 Features

* **ci:** add disable-gcs-upload input ([#933](https://github.com/grafana/plugin-ci-workflows/issues/933)) ([7478240](https://github.com/grafana/plugin-ci-workflows/commit/7478240abce6af0900f29c6940da221e9e0d4813))


### 🐛 Bug Fixes

* **security/unknown/tests/simple-backend:** update module github.com/klauspost/compress to v1.18.7 [security] ([#879](https://github.com/grafana/plugin-ci-workflows/issues/879)) ([846192c](https://github.com/grafana/plugin-ci-workflows/commit/846192ceaa86b9752db138d4f1fd322e361ff8dd))
* **security/unknown/tests/simple-backend:** update module go.opentelemetry.io/otel to v1.44.0 [security] ([#878](https://github.com/grafana/plugin-ci-workflows/issues/878)) ([26ee99d](https://github.com/grafana/plugin-ci-workflows/commit/26ee99d981dd7c26d32af35a33a3ed0a4e165e8f))


### ✅ Tests

* classify renovate-approve.yml in workflow consistency test ([#897](https://github.com/grafana/plugin-ci-workflows/issues/897)) ([fc03568](https://github.com/grafana/plugin-ci-workflows/commit/fc0356882c5f968a72e935855d964586e19b7404))


### 🤖 Continuous Integrations

* approve renovate updates on a schedule so auto-merge can fire ([#886](https://github.com/grafana/plugin-ci-workflows/issues/886)) ([33abff7](https://github.com/grafana/plugin-ci-workflows/commit/33abff7b7ba89cfeed03a6aac413a3c5922eb8e2))
* **renovate-approve:** label needs-human verdicts for filtering ([#906](https://github.com/grafana/plugin-ci-workflows/issues/906)) ([7440dca](https://github.com/grafana/plugin-ci-workflows/commit/7440dca34e126a7ef5983002598a58d3a1cb3adf))


### 🔧 Chores

* **cd:** default Slack notifications to #grafana-catalog-ci ([#896](https://github.com/grafana/plugin-ci-workflows/issues/896)) ([883e566](https://github.com/grafana/plugin-ci-workflows/commit/883e5661fef2e2e3a70787c073916c9d74f3aa76))
* **deps:** update actions/attest-build-provenance action to v4.1.1 ([#891](https://github.com/grafana/plugin-ci-workflows/issues/891)) ([8700ad1](https://github.com/grafana/plugin-ci-workflows/commit/8700ad1d47f71225e590ca774f21a06ed87319ca))
* **deps:** update actions/attest-build-provenance action to v4.2.2 ([#919](https://github.com/grafana/plugin-ci-workflows/issues/919)) ([7b7460f](https://github.com/grafana/plugin-ci-workflows/commit/7b7460f61502b32bfcbce95e34c3fc64220a0385))
* **deps:** update actions/cache action to v5.1.0 ([#901](https://github.com/grafana/plugin-ci-workflows/issues/901)) ([3822eaa](https://github.com/grafana/plugin-ci-workflows/commit/3822eaaf9d12ac6d086f89f8840d90e348d70ee4))
* **deps:** update actions/checkout action to v6.1.0 ([#902](https://github.com/grafana/plugin-ci-workflows/issues/902)) ([99fedb9](https://github.com/grafana/plugin-ci-workflows/commit/99fedb9ba38aa16f7cff3260c4c5a9a0ff54e24e))
* **deps:** update actions/setup-go action to v6.5.0 ([#903](https://github.com/grafana/plugin-ci-workflows/issues/903)) ([62e1368](https://github.com/grafana/plugin-ci-workflows/commit/62e13684401c3058dc58af4b47122c48f7034885))
* **deps:** update actions/setup-node action to v6.5.0 ([#904](https://github.com/grafana/plugin-ci-workflows/issues/904)) ([ee07245](https://github.com/grafana/plugin-ci-workflows/commit/ee07245dd10932a94bcf9933e0fbfc72e2ae7358))
* **deps:** update anthropics/claude-code-action action to v1.0.187 ([#912](https://github.com/grafana/plugin-ci-workflows/issues/912)) ([5b6af9c](https://github.com/grafana/plugin-ci-workflows/commit/5b6af9cacb9c45b5e171a94483e99616d7d201d9))
* **deps:** update anthropics/claude-code-action action to v1.0.189 ([#917](https://github.com/grafana/plugin-ci-workflows/issues/917)) ([9c9d194](https://github.com/grafana/plugin-ci-workflows/commit/9c9d194feaa1167a04ae950d5ca204db234eacbf))
* **deps:** update dependency @emotion/css to v11.13.5 ([#889](https://github.com/grafana/plugin-ci-workflows/issues/889)) ([6350b48](https://github.com/grafana/plugin-ci-workflows/commit/6350b48ab775e85d3d006df1e01c4966784bac5e))
* **deps:** update dependency @grafana/plugin-e2e to v3.10.0 ([#890](https://github.com/grafana/plugin-ci-workflows/issues/890)) ([897df51](https://github.com/grafana/plugin-ci-workflows/commit/897df5178bd7b33f0e07e34b9238e34af3741189))
* **deps:** update dependency @grafana/plugin-e2e to v3.11.0 ([#920](https://github.com/grafana/plugin-ci-workflows/issues/920)) ([6802746](https://github.com/grafana/plugin-ci-workflows/commit/6802746142d5ae5c67de9113e056ec3630f1705a))
* **deps:** update dependency @grafana/tsconfig to v2.2.0 ([#907](https://github.com/grafana/plugin-ci-workflows/issues/907)) ([fc8e779](https://github.com/grafana/plugin-ci-workflows/commit/fc8e7790ce82f63242e13a65cb200bae16c4e2e4))
* **deps:** update dependency @playwright/test to v1.62.1 ([#908](https://github.com/grafana/plugin-ci-workflows/issues/908)) ([2f91aab](https://github.com/grafana/plugin-ci-workflows/commit/2f91aabb3d21e17445005f5934d5950d5ff817b5))
* **deps:** update dependency sass to v1.102.0 ([#909](https://github.com/grafana/plugin-ci-workflows/issues/909)) ([c364f02](https://github.com/grafana/plugin-ci-workflows/commit/c364f0200e27f92a4ddccbdf0544a79d96b0dc16))
* **deps:** update dependency sass-loader to v13.3.3 ([#861](https://github.com/grafana/plugin-ci-workflows/issues/861)) ([e039515](https://github.com/grafana/plugin-ci-workflows/commit/e03951549f5056502b7eee1a78c360b938cbfedb))
* **deps:** update dependency semver to v7.8.5 ([#910](https://github.com/grafana/plugin-ci-workflows/issues/910)) ([54a4218](https://github.com/grafana/plugin-ci-workflows/commit/54a42185eb467969e8ef4d1b26ef4922f6b7c6e5))
* **deps:** update dependency style-loader to v3.3.4 ([#862](https://github.com/grafana/plugin-ci-workflows/issues/862)) ([72ac760](https://github.com/grafana/plugin-ci-workflows/commit/72ac7607717508c8ba5661b0105fa8b59164a5b2))
* **deps:** update dependency terser-webpack-plugin to v5.6.1 ([#865](https://github.com/grafana/plugin-ci-workflows/issues/865)) ([b39dbe9](https://github.com/grafana/plugin-ci-workflows/commit/b39dbe98089517e47edbadcc981156f448900c58))
* **deps:** update dependency trufflehog to v3.96.0 ([#911](https://github.com/grafana/plugin-ci-workflows/issues/911)) ([1521536](https://github.com/grafana/plugin-ci-workflows/commit/1521536da7d12a91597973ae0fc6c90b8a46bbbe))
* **deps:** update dependency webpack to v5.109.2 ([#916](https://github.com/grafana/plugin-ci-workflows/issues/916)) ([c34ae55](https://github.com/grafana/plugin-ci-workflows/commit/c34ae559cbebf10e808aa40b7574739ebc302c80))
* **deps:** update golang.org/x/exp digest to b88d891 ([#876](https://github.com/grafana/plugin-ci-workflows/issues/876)) ([62ba1d5](https://github.com/grafana/plugin-ci-workflows/commit/62ba1d56fdbd8314651a07a5b94564358a173051))
* **deps:** update golangci/golangci-lint-action action to v9.3.0 ([#922](https://github.com/grafana/plugin-ci-workflows/issues/922)) ([d02a401](https://github.com/grafana/plugin-ci-workflows/commit/d02a401f522f2d8aa971170667cfe12940c79653))
* **deps:** update grafana monorepo to v13.1.1 ([#898](https://github.com/grafana/plugin-ci-workflows/issues/898)) ([59d2588](https://github.com/grafana/plugin-ci-workflows/commit/59d25885d13068d305111767d600657fe0c63cbd))
* **deps:** update grafana monorepo to v13.1.3 ([#913](https://github.com/grafana/plugin-ci-workflows/issues/913)) ([38304eb](https://github.com/grafana/plugin-ci-workflows/commit/38304eb332bea24598b3988cfd1c5194cd045ad3))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v2.0.1 ([#914](https://github.com/grafana/plugin-ci-workflows/issues/914)) ([70b77df](https://github.com/grafana/plugin-ci-workflows/commit/70b77df2d252d8501d3912b67697e34d4ed35852))
* **deps:** update module github.com/apache/arrow-go/v18 to v18.7.0 ([#923](https://github.com/grafana/plugin-ci-workflows/issues/923)) ([9678505](https://github.com/grafana/plugin-ci-workflows/commit/96785050e0548988bc705d92991f5a3fa5fe4d1b))
* **deps:** update module github.com/burntsushi/toml to v1.6.0 ([#924](https://github.com/grafana/plugin-ci-workflows/issues/924)) ([e5f72a8](https://github.com/grafana/plugin-ci-workflows/commit/e5f72a83455662f741202c2db92a9e9f5c6b2adb))
* **deps:** update module github.com/clipperhouse/displaywidth to v0.11.0 ([#925](https://github.com/grafana/plugin-ci-workflows/issues/925)) ([75e0a4f](https://github.com/grafana/plugin-ci-workflows/commit/75e0a4f78d0ebb2cb2fc896fc7a6533c07b729a6))
* **deps:** update module github.com/fatih/color to v1.19.0 ([#926](https://github.com/grafana/plugin-ci-workflows/issues/926)) ([92b716c](https://github.com/grafana/plugin-ci-workflows/commit/92b716cf02c6efe3ae4e2debe0214d8d59ec10c1))
* **deps:** update module github.com/go-logr/logr to v1.4.4 ([#893](https://github.com/grafana/plugin-ci-workflows/issues/893)) ([950e893](https://github.com/grafana/plugin-ci-workflows/commit/950e8932311efc701d912eaa06d073af4dc5f33b))
* **deps:** update module github.com/goccy/go-yaml to v1.19.2 ([#928](https://github.com/grafana/plugin-ci-workflows/issues/928)) ([ae19360](https://github.com/grafana/plugin-ci-workflows/commit/ae193605a455b534d8f80caefa04d30533ffafe0))
* **deps:** update module github.com/grafana/otel-profiling-go to v0.6.0 ([#930](https://github.com/grafana/plugin-ci-workflows/issues/930)) ([e34803d](https://github.com/grafana/plugin-ci-workflows/commit/e34803d531e154a0039184e7e65b292a953c5c83))
* **deps:** update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.12 ([#863](https://github.com/grafana/plugin-ci-workflows/issues/863)) ([9faca1e](https://github.com/grafana/plugin-ci-workflows/commit/9faca1e03c79207bdd35a3a6558bb6f7843a7973))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.30.0 ([#931](https://github.com/grafana/plugin-ci-workflows/issues/931)) ([c0989d2](https://github.com/grafana/plugin-ci-workflows/commit/c0989d248714d9706328cbd1048d7b9f245a1123))
* **deps:** update module github.com/hashicorp/go-plugin to v1.8.0 ([#932](https://github.com/grafana/plugin-ci-workflows/issues/932)) ([c77e7b8](https://github.com/grafana/plugin-ci-workflows/commit/c77e7b83eeaca7931307203f91f89d38485d7005))
* **deps:** update module github.com/klauspost/compress to v1.19.2 ([#927](https://github.com/grafana/plugin-ci-workflows/issues/927)) ([de3bbfe](https://github.com/grafana/plugin-ci-workflows/commit/de3bbfe7e26ea16897cf38a5d6c41718e625e007))
* **deps:** update module github.com/mattn/go-colorable to v0.1.15 ([#864](https://github.com/grafana/plugin-ci-workflows/issues/864)) ([045cada](https://github.com/grafana/plugin-ci-workflows/commit/045cada3f3c1ba102e97d1807757bf220102a0c0))
* **deps:** update module github.com/mattn/go-isatty to v0.0.24 ([#894](https://github.com/grafana/plugin-ci-workflows/issues/894)) ([4a904fe](https://github.com/grafana/plugin-ci-workflows/commit/4a904fe353a07c3a7a3bb517363c2f8a1e4236c8))
* **deps:** update module github.com/pierrec/lz4/v4 to v4.1.27 ([#895](https://github.com/grafana/plugin-ci-workflows/issues/895)) ([2e94e89](https://github.com/grafana/plugin-ci-workflows/commit/2e94e89f6abb11ef3c57b6418ac18cf5b761b8fd))
* **deps:** update module github.com/pierrec/lz4/v4 to v4.1.28 ([#915](https://github.com/grafana/plugin-ci-workflows/issues/915)) ([b078ddc](https://github.com/grafana/plugin-ci-workflows/commit/b078ddcf9c97581329b9269be69ffb72b35aeb2f))
* **deps:** update module go.yaml.in/yaml/v2 to v2.4.4 ([#888](https://github.com/grafana/plugin-ci-workflows/issues/888)) ([e675b8a](https://github.com/grafana/plugin-ci-workflows/commit/e675b8a822997fc4853796cc26c7a54e9d9b39f3))
* **deps:** update pnpm/action-setup action to v6.0.10 ([#918](https://github.com/grafana/plugin-ci-workflows/issues/918)) ([a5732ce](https://github.com/grafana/plugin-ci-workflows/commit/a5732ce8ac72005742bed6381bd7e4de5dd6e45c))
* **deps:** update pnpm/action-setup action to v6.0.9 ([#899](https://github.com/grafana/plugin-ci-workflows/issues/899)) ([6d6e449](https://github.com/grafana/plugin-ci-workflows/commit/6d6e449e900181cf89c61bca014b8e5db5f57305))
* **deps:** update softprops/action-gh-release action to v3.0.2 ([#900](https://github.com/grafana/plugin-ci-workflows/issues/900)) ([0a6c0dc](https://github.com/grafana/plugin-ci-workflows/commit/0a6c0dcc0bdae6bec854283fddbafc2ec70a542d))

## [11.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v10.2.0...ci-cd-workflows/v11.0.0) (2026-07-31)


### ⚠ BREAKING CHANGES

* **cd:** publish plugin docs to latest/ instead of versioned dirs ([#837](https://github.com/grafana/plugin-ci-workflows/issues/837))

### 🎉 Features

* **cd:** publish plugin docs to latest/ instead of versioned dirs ([#837](https://github.com/grafana/plugin-ci-workflows/issues/837)) ([49a5ea5](https://github.com/grafana/plugin-ci-workflows/commit/49a5ea512aa9d88a44bd2dd8a4361857a2f053a0))


### 🐛 Bug Fixes

* **package:** prune every backend's binaries from os+arch zips ([#882](https://github.com/grafana/plugin-ci-workflows/issues/882)) ([a9171b1](https://github.com/grafana/plugin-ci-workflows/commit/a9171b1165ab5cd1572ab9edb6133d23970b97c8))
* **release-please:** run tagged-references from the base branch ([#880](https://github.com/grafana/plugin-ci-workflows/issues/880)) ([ecccaa3](https://github.com/grafana/plugin-ci-workflows/commit/ecccaa3e3c2b17627a710a1374eee39c1364c4cd))
* **security/high/tests/simple-backend:** update module google.golang.org/grpc to v1.82.1 [security] ([#874](https://github.com/grafana/plugin-ci-workflows/issues/874)) ([1a7f4d3](https://github.com/grafana/plugin-ci-workflows/commit/1a7f4d36ddaf8a8910c5ab6314502e7869ee3795))
* **security/unknown/tests/act:** update module golang.org/x/text to v0.39.0 [security] ([#871](https://github.com/grafana/plugin-ci-workflows/issues/871)) ([2affc0d](https://github.com/grafana/plugin-ci-workflows/commit/2affc0df4826a81c33099f780c7229fa194d81ba))
* **security/unknown/tests/simple-backend:** update module golang.org/x/net to v0.56.0 [security] ([#872](https://github.com/grafana/plugin-ci-workflows/issues/872)) ([4bfe601](https://github.com/grafana/plugin-ci-workflows/commit/4bfe601be3107121ee6af1d69d220b7184bed0a5))


### ✅ Tests

* **act:** cover packaging of an app with a nested datasource backend ([#883](https://github.com/grafana/plugin-ci-workflows/issues/883)) ([f00cb18](https://github.com/grafana/plugin-ci-workflows/commit/f00cb189d1d1190dd69041382f645b68e76c1d3a))


### 🤖 Continuous Integrations

* **act-tests:** publish test results to the run summary ([#884](https://github.com/grafana/plugin-ci-workflows/issues/884)) ([ff89e76](https://github.com/grafana/plugin-ci-workflows/commit/ff89e762b299f6d7bbc73642db4236ab1406287d))


### 🔧 Chores

* **deps:** update module github.com/mattn/go-isatty to v0.0.23 ([#866](https://github.com/grafana/plugin-ci-workflows/issues/866)) ([c4f1a1e](https://github.com/grafana/plugin-ci-workflows/commit/c4f1a1e214be201fa609b9d30739f28aabdefb16))
* **deps:** update module github.com/olekukonko/ll to v0.1.8 ([#868](https://github.com/grafana/plugin-ci-workflows/issues/868)) ([e871285](https://github.com/grafana/plugin-ci-workflows/commit/e87128564a98b0b3cd28713e055381d0fa5d67b4))

## [10.2.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v10.1.0...ci-cd-workflows/v10.2.0) (2026-07-21)


### 🎉 Features

* **cd:** add labels to Argo PRs via argo-workflow-pull-request-labels input ([#829](https://github.com/grafana/plugin-ci-workflows/issues/829)) ([3b41bde](https://github.com/grafana/plugin-ci-workflows/commit/3b41bde617509332d77d9b864f2d481e215d02a5))
* Make docs sync directory configurable ([#824](https://github.com/grafana/plugin-ci-workflows/issues/824)) ([53ea118](https://github.com/grafana/plugin-ci-workflows/commit/53ea11853b838bc018d6b2f6effee75b1aa003ab))


### 🐛 Bug Fixes

* **cd:** stop sending provenance attestation to GCOM ([#815](https://github.com/grafana/plugin-ci-workflows/issues/815)) ([d87a4f6](https://github.com/grafana/plugin-ci-workflows/commit/d87a4f69604df8b10a864f4619b11b511554a13e))
* **security/high/tests/simple-frontend-pnpm:** update pnpm to v11.8.0 [security] ([#848](https://github.com/grafana/plugin-ci-workflows/issues/848)) ([f1677d5](https://github.com/grafana/plugin-ci-workflows/commit/f1677d581793615d9da6344e89b6e45f78e56c2f))


### 🤖 Continuous Integrations

* add manual trigger to release-please workflow ([#831](https://github.com/grafana/plugin-ci-workflows/issues/831)) ([84ad3c8](https://github.com/grafana/plugin-ci-workflows/commit/84ad3c8a44bf33c2ced5ee59e481c6e5986b1ea6))


### 🔧 Chores

* **deps:** update dependency @grafana/data to v13.1.0 ([#851](https://github.com/grafana/plugin-ci-workflows/issues/851)) ([c56d312](https://github.com/grafana/plugin-ci-workflows/commit/c56d3125ebaf29bd3e1dbdb02a476ccd96540bd2))
* **deps:** update dependency @grafana/i18n to v13.1.0 ([#852](https://github.com/grafana/plugin-ci-workflows/issues/852)) ([13147c3](https://github.com/grafana/plugin-ci-workflows/commit/13147c31db96bc75e2a208d2bddddac9cd0fe9d1))
* **deps:** update dependency @grafana/runtime to v13.1.0 ([#853](https://github.com/grafana/plugin-ci-workflows/issues/853)) ([add6058](https://github.com/grafana/plugin-ci-workflows/commit/add605863b5db42906a7515ad08a62d6cfa7b3e3))
* **deps:** update dependency @grafana/schema to v13.1.0 ([#854](https://github.com/grafana/plugin-ci-workflows/issues/854)) ([2ff898c](https://github.com/grafana/plugin-ci-workflows/commit/2ff898c68ad7945044f9f2f2243da396cc56b9bc))
* **deps:** update dependency @grafana/ui to v13.1.0 ([#855](https://github.com/grafana/plugin-ci-workflows/issues/855)) ([bf7c47c](https://github.com/grafana/plugin-ci-workflows/commit/bf7c47ceefcc1a3a3bce1de46a35519276e3df84))
* **deps:** update dependency @swc/helpers to v0.5.23 ([#856](https://github.com/grafana/plugin-ci-workflows/issues/856)) ([27aa3ab](https://github.com/grafana/plugin-ci-workflows/commit/27aa3ab3e5e0678ae569549361e27ae5445204a5))
* **deps:** update dependency @types/node to v20.19.43 ([#857](https://github.com/grafana/plugin-ci-workflows/issues/857)) ([1af13cf](https://github.com/grafana/plugin-ci-workflows/commit/1af13cf38606212b0b285e63ca69ac7956be43e1))
* **deps:** update dependency @types/react to v18.3.31 ([#858](https://github.com/grafana/plugin-ci-workflows/issues/858)) ([49d1cc3](https://github.com/grafana/plugin-ci-workflows/commit/49d1cc3691571aec24962c5dd7663f495efea41c))
* **deps:** update dependency eslint to v9.39.5 ([#859](https://github.com/grafana/plugin-ci-workflows/issues/859)) ([5019392](https://github.com/grafana/plugin-ci-workflows/commit/50193920181761c0da62a49e7f0cdadba477b514))
* **deps:** update dependency eslint-webpack-plugin to v5.0.3 ([#860](https://github.com/grafana/plugin-ci-workflows/issues/860)) ([fccff25](https://github.com/grafana/plugin-ci-workflows/commit/fccff25ec2a5de97c0e1966a8adc162c040dc8e3))
* **deps:** update dependency trufflehog to v3.95.7 ([#832](https://github.com/grafana/plugin-ci-workflows/issues/832)) ([865bc00](https://github.com/grafana/plugin-ci-workflows/commit/865bc00f71fd38374ec3a4965e108ed8bfd7f4e8))
* **deps:** update dependency trufflehog to v3.95.8 ([#839](https://github.com/grafana/plugin-ci-workflows/issues/839)) ([8282cc8](https://github.com/grafana/plugin-ci-workflows/commit/8282cc8fa759ced5bf87e0f4b695a5a171291f65))
* **deps:** update dependency trufflehog to v3.95.9 ([#845](https://github.com/grafana/plugin-ci-workflows/issues/845)) ([95373b1](https://github.com/grafana/plugin-ci-workflows/commit/95373b16490376a89e18bf2163d20fed2f1cf9f3))
* **main:** release plugins-frontend-e2e-against-stack 1.1.0 ([#473](https://github.com/grafana/plugin-ci-workflows/issues/473)) ([5f89001](https://github.com/grafana/plugin-ci-workflows/commit/5f8900127a773ddbbe44e516d981836276a03c18))
* **main:** release plugins-frontend-e2e-against-stack 1.1.1 ([#826](https://github.com/grafana/plugin-ci-workflows/issues/826)) ([1ae9a99](https://github.com/grafana/plugin-ci-workflows/commit/1ae9a99e6177e3daec3530491ab43e203a97714a))
* **main:** release plugins-frontend-e2e-against-stack 1.1.2 ([#834](https://github.com/grafana/plugin-ci-workflows/issues/834)) ([71377d7](https://github.com/grafana/plugin-ci-workflows/commit/71377d7b1a6ab5880c14dc979ff328de1833cea2))
* **main:** release plugins-frontend-e2e-against-stack 1.1.3 ([#835](https://github.com/grafana/plugin-ci-workflows/issues/835)) ([726162d](https://github.com/grafana/plugin-ci-workflows/commit/726162d57ac5c73ea11c27ecefce6085c181a844))
* **renovate:** extend shared grafana-catalog-team preset ([#846](https://github.com/grafana/plugin-ci-workflows/issues/846)) ([8367c03](https://github.com/grafana/plugin-ci-workflows/commit/8367c032d68765ef3181794663730947db40f90d))
* **version-bump-changelog:** add pr creation and signed commits ([#780](https://github.com/grafana/plugin-ci-workflows/issues/780)) ([62d4239](https://github.com/grafana/plugin-ci-workflows/commit/62d4239b0781e59478a07866e0c721388e3c0d53))

## [10.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v10.0.1...ci-cd-workflows/v10.1.0) (2026-06-23)


### 🎉 Features

* **cd:** remove docs publishing via direct push, pr is now the default ([#813](https://github.com/grafana/plugin-ci-workflows/issues/813)) ([91a8891](https://github.com/grafana/plugin-ci-workflows/commit/91a8891c4fb32f4d473d7f1569e4c606c80a921a))
* **cd:** support publishing docs to website via PR rather than direct push ([#783](https://github.com/grafana/plugin-ci-workflows/issues/783)) ([37ca5b8](https://github.com/grafana/plugin-ci-workflows/commit/37ca5b80175652b3a05393c8165989989d5ed2de))


### 🔧 Chores

* **deps:** update ci tool versions to v3.95.6 ([#809](https://github.com/grafana/plugin-ci-workflows/issues/809)) ([2bd1177](https://github.com/grafana/plugin-ci-workflows/commit/2bd11770dac6fb8f7ad70110c539fc24530ee350))

## [10.0.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v10.0.0...ci-cd-workflows/v10.0.1) (2026-06-19)


### 🐛 Bug Fixes

* **ci:** fix playwright tests crashing in CI ([#806](https://github.com/grafana/plugin-ci-workflows/issues/806)) ([0e08d4d](https://github.com/grafana/plugin-ci-workflows/commit/0e08d4dc2be7320ebf527d0b9aed36a331c2b860))


### 🔧 Chores

* **deps:** update grafana/shared-workflows/get-vault-secrets action to v2.0.0 - abandoned ([#795](https://github.com/grafana/plugin-ci-workflows/issues/795)) ([c8dd91b](https://github.com/grafana/plugin-ci-workflows/commit/c8dd91beda263800f0f29e8ea969ec296ea55ac6))

## [10.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v9.0.0...ci-cd-workflows/v10.0.0) (2026-06-18)


### ⚠ BREAKING CHANGES

* bump e2e-version action to v3.0.0 ([#777](https://github.com/grafana/plugin-ci-workflows/issues/777))

### 🎉 Features

* bump e2e-version action to v3.0.0 ([#777](https://github.com/grafana/plugin-ci-workflows/issues/777)) ([ee75068](https://github.com/grafana/plugin-ci-workflows/commit/ee75068536be32cee859647f4884844c64ce074e))
* make act test as a required check for PR ([#715](https://github.com/grafana/plugin-ci-workflows/issues/715)) ([309a9e3](https://github.com/grafana/plugin-ci-workflows/commit/309a9e3c27672648588dc3dc55c39cd9c57cbd8b))
* **playwright:** add playwright-browsers input for E2E installs ([#772](https://github.com/grafana/plugin-ci-workflows/issues/772)) ([d2b067d](https://github.com/grafana/plugin-ci-workflows/commit/d2b067d7de846d90d7455629f80ddf86d9db6849))


### 🐛 Bug Fixes

* **cd:** update softprops/action-gh-release to v3 ([#781](https://github.com/grafana/plugin-ci-workflows/issues/781)) ([9bf0584](https://github.com/grafana/plugin-ci-workflows/commit/9bf058420a71aa86cdcfa679657f37e5ea596206))
* **ci:** restrict GITHUB_TOKEN permissions in pr-checks-workflow-references ([#784](https://github.com/grafana/plugin-ci-workflows/issues/784)) ([74e4940](https://github.com/grafana/plugin-ci-workflows/commit/74e49404531a95f87da58caa5cdc1611c4413ef9))
* **tests:** improve TOCTOU checks in getFreePort ([#753](https://github.com/grafana/plugin-ci-workflows/issues/753)) ([15245d9](https://github.com/grafana/plugin-ci-workflows/commit/15245d99fdf155ed1e9c3ef31a4e8959d38af453))


### 🤖 Continuous Integrations

* sign release-please commits ([#779](https://github.com/grafana/plugin-ci-workflows/issues/779)) ([6b4b1c9](https://github.com/grafana/plugin-ci-workflows/commit/6b4b1c9c3a083c50fb4582c7cc0f01774b4d2cef))


### 🔧 Chores

* **ci:** skip act tests for rolling release restore automated commits ([#802](https://github.com/grafana/plugin-ci-workflows/issues/802)) ([9f7496b](https://github.com/grafana/plugin-ci-workflows/commit/9f7496bb5886a922ddf1e91e3e7acb24aa432561))
* **deps:** update actions/cache action to v5.0.5 ([#756](https://github.com/grafana/plugin-ci-workflows/issues/756)) ([3bdb5e0](https://github.com/grafana/plugin-ci-workflows/commit/3bdb5e0cee32485d94140e7083b465908bd4da40))
* **deps:** update actions/checkout action to v6.0.3 ([#773](https://github.com/grafana/plugin-ci-workflows/issues/773)) ([feb7de9](https://github.com/grafana/plugin-ci-workflows/commit/feb7de9055df9e767976f25faffb29512900c69a))
* **deps:** update actions/setup-node action to v6.4.0 ([#761](https://github.com/grafana/plugin-ci-workflows/issues/761)) ([d55c0be](https://github.com/grafana/plugin-ci-workflows/commit/d55c0bea3e64adaef1cd2a5fc80f0a46cfa2102e))
* **deps:** update dependency act to v0.2.88 ([#757](https://github.com/grafana/plugin-ci-workflows/issues/757)) ([b76244e](https://github.com/grafana/plugin-ci-workflows/commit/b76244ebba663cdbbad9c86d336dd9e7f2d6a509))
* **deps:** update dependency act to v0.2.89 ([#776](https://github.com/grafana/plugin-ci-workflows/issues/776)) ([6345c23](https://github.com/grafana/plugin-ci-workflows/commit/6345c23aac7138eb4319632e240d68f5bec2b889))
* **deps:** update dependency golangci-lint to v2.12.2 ([#770](https://github.com/grafana/plugin-ci-workflows/issues/770)) ([9b7b160](https://github.com/grafana/plugin-ci-workflows/commit/9b7b160b4a4c6d91636bb206b0654849e25eda3e))
* **deps:** update dependency plugin-validator to v0.41.0 ([#762](https://github.com/grafana/plugin-ci-workflows/issues/762)) ([98fe2aa](https://github.com/grafana/plugin-ci-workflows/commit/98fe2aa0e34546fca40e13a2a92861aa979ff42b))
* **deps:** update dependency trufflehog to v3.95.3 ([#763](https://github.com/grafana/plugin-ci-workflows/issues/763)) ([b588633](https://github.com/grafana/plugin-ci-workflows/commit/b58863375b6edf0bc42d72d2335e4472535c7137))
* **deps:** update dependency trufflehog to v3.95.5 ([#778](https://github.com/grafana/plugin-ci-workflows/issues/778)) ([545eb9b](https://github.com/grafana/plugin-ci-workflows/commit/545eb9b370b42b804dad8f9eddf45fee342dd49e))
* **deps:** update golangci/golangci-lint-action action to v9.2.1 ([#767](https://github.com/grafana/plugin-ci-workflows/issues/767)) ([044103d](https://github.com/grafana/plugin-ci-workflows/commit/044103d9da22257e47f7901dda012457382ead4c))
* **deps:** update googleapis/release-please-action action to v5 - abandoned ([#794](https://github.com/grafana/plugin-ci-workflows/issues/794)) ([fed734f](https://github.com/grafana/plugin-ci-workflows/commit/fed734feafc3d3f8d123b791aeb708a263d19a30))
* **deps:** update grafana/shared-workflows/create-github-app-token action to v0.3.1 ([#792](https://github.com/grafana/plugin-ci-workflows/issues/792)) ([33ca773](https://github.com/grafana/plugin-ci-workflows/commit/33ca773178b13fb9db12e756117fde47ded6b48e))
* **deps:** update grafana/shared-workflows/login-to-gar action to v1.0.3 ([#769](https://github.com/grafana/plugin-ci-workflows/issues/769)) ([97edac2](https://github.com/grafana/plugin-ci-workflows/commit/97edac2981cbef759a025e2381f9040313f4787d))
* **deps:** update grafana/shared-workflows/trigger-argo-workflow action to v2.0.0 ([#796](https://github.com/grafana/plugin-ci-workflows/issues/796)) ([983d2bd](https://github.com/grafana/plugin-ci-workflows/commit/983d2bd0819a71d23e48ad33cbc080d7340747d5))
* **deps:** update mage to v1.17.2 ([#798](https://github.com/grafana/plugin-ci-workflows/issues/798)) ([ea0a95b](https://github.com/grafana/plugin-ci-workflows/commit/ea0a95bc67bd0aed18a1f83b3b5df3b60ad82afc))
* **deps:** update softprops/action-gh-release action to v2.6.2 ([#760](https://github.com/grafana/plugin-ci-workflows/issues/760)) ([06f4772](https://github.com/grafana/plugin-ci-workflows/commit/06f4772b9780502f3773c6dd57b78511b9ceb41b))
* **deps:** update step-security/harden-runner action to v2.19.4 ([#764](https://github.com/grafana/plugin-ci-workflows/issues/764)) ([0f2f73e](https://github.com/grafana/plugin-ci-workflows/commit/0f2f73ef6518eecae1e41e3323066da038d72a86))
* **deps:** update tj-actions/changed-files action to v47 ([#797](https://github.com/grafana/plugin-ci-workflows/issues/797)) ([e606700](https://github.com/grafana/plugin-ci-workflows/commit/e6067003bf532c5e5fe6e2e2605f25e517af8802))
* disable renovate dependency dashboard ([#785](https://github.com/grafana/plugin-ci-workflows/issues/785)) ([c443dd1](https://github.com/grafana/plugin-ci-workflows/commit/c443dd1f1ecdd039bb3985c67322ec57b870aebd))
* group renovate GitHub Actions and CI tool updates ([#790](https://github.com/grafana/plugin-ci-workflows/issues/790)) ([d09fc1c](https://github.com/grafana/plugin-ci-workflows/commit/d09fc1c28dba74a409b0c8af44c6cc700d9c7d4d))
* **tests:** migrate simple-frontend-yarn test plugin to yarn v4 ([#750](https://github.com/grafana/plugin-ci-workflows/issues/750)) ([bf5f4a9](https://github.com/grafana/plugin-ci-workflows/commit/bf5f4a95ae6be27ac90daa3848bba652862e1969))

## [9.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v8.0.1...ci-cd-workflows/v9.0.0) (2026-05-28)


### ⚠ BREAKING CHANGES

* **ci:** use `package_json_file` in `pnpm/action-setup` ([#752](https://github.com/grafana/plugin-ci-workflows/issues/752))

### 🎉 Features

* **ci:** use `package_json_file` in `pnpm/action-setup` ([#752](https://github.com/grafana/plugin-ci-workflows/issues/752)) ([919febd](https://github.com/grafana/plugin-ci-workflows/commit/919febdc1eca10453811eaeeab304c35f99fc28f))
* **playwright:** add max-parallel and customizable timeouts, add docker logs on Grafana startup failure ([#711](https://github.com/grafana/plugin-ci-workflows/issues/711)) ([a879e03](https://github.com/grafana/plugin-ci-workflows/commit/a879e03d59ec00233a141273ad7d10d0fbbff526))


### 🔧 Chores

* **deps:** update default Go version to 1.26 ([#745](https://github.com/grafana/plugin-ci-workflows/issues/745)) ([2ba6cdd](https://github.com/grafana/plugin-ci-workflows/commit/2ba6cdd6b3dafd2053500b64ff19951dadf1e208))
* **security:** test plugins: harden security and update packages ([#746](https://github.com/grafana/plugin-ci-workflows/issues/746)) ([1215545](https://github.com/grafana/plugin-ci-workflows/commit/1215545ec6ab4d35f9a0cd7d1e4ba10cd7de93d6))

## [8.0.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v8.0.0...ci-cd-workflows/v8.0.1) (2026-05-22)


### 🐛 Bug Fixes

* **cd:** install jq via apk in publish-docs (docs-base is alpine) ([#741](https://github.com/grafana/plugin-ci-workflows/issues/741)) ([58f76d0](https://github.com/grafana/plugin-ci-workflows/commit/58f76d0c28b82728429b8a6cabc0dee85cfddd5e))


### 🔧 Chores

* **setup:** bump `pnpm/action-setup` from v5.0.0 to v6.0.8 ([#738](https://github.com/grafana/plugin-ci-workflows/issues/738)) ([8df9930](https://github.com/grafana/plugin-ci-workflows/commit/8df9930bfc0bc7467101222b790d95cecd490647))

## [8.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v7.3.1...ci-cd-workflows/v8.0.0) (2026-05-20)


### ⚠ BREAKING CHANGES

* **security:** migrate ci-cd workflows to GitHub App auth to GATB ([#722](https://github.com/grafana/plugin-ci-workflows/issues/722))
* **security:** migrate version-bump-changelog workflow to GitHub App auth to GATB ([#730](https://github.com/grafana/plugin-ci-workflows/issues/730))
* **security:** migrate release-please workflow to GitHub App auth to GATB ([#729](https://github.com/grafana/plugin-ci-workflows/issues/729))
* **playwright:** bump e2e-version to v2.0.0 ([#695](https://github.com/grafana/plugin-ci-workflows/issues/695))

### 🎉 Features

* enable race detector by default ([#707](https://github.com/grafana/plugin-ci-workflows/issues/707)) ([6af2e54](https://github.com/grafana/plugin-ci-workflows/commit/6af2e54b6d583a8e955907d11a7d527c9ba9cb39))
* **playwright:** bump e2e-version to v2.0.0 ([#695](https://github.com/grafana/plugin-ci-workflows/issues/695)) ([e4d529b](https://github.com/grafana/plugin-ci-workflows/commit/e4d529bb30db26ad7da0ed4880e63535be2e59e8))
* **security:** migrate ci-cd workflows to GitHub App auth to GATB ([#722](https://github.com/grafana/plugin-ci-workflows/issues/722)) ([4115f12](https://github.com/grafana/plugin-ci-workflows/commit/4115f1223c34d419433be359d298f69e46679cf9))
* **security:** migrate release-please workflow to GitHub App auth to GATB ([#729](https://github.com/grafana/plugin-ci-workflows/issues/729)) ([a3744ba](https://github.com/grafana/plugin-ci-workflows/commit/a3744ba1073c7edc9e949a481ec26934e62f62a2))
* **security:** migrate version-bump-changelog workflow to GitHub App auth to GATB ([#730](https://github.com/grafana/plugin-ci-workflows/issues/730)) ([cae3d21](https://github.com/grafana/plugin-ci-workflows/commit/cae3d2109a5f83cfb3eff7f90d22f80c2b549174))


### 🐛 Bug Fixes

* **cd:** pass provenance attestation to catalog publish ([#704](https://github.com/grafana/plugin-ci-workflows/issues/704)) ([d99acfa](https://github.com/grafana/plugin-ci-workflows/commit/d99acfa1db91cf3f344d999f0ac57f97e3e8f1ca))
* **ci:** fix app name for release-please commits ([#728](https://github.com/grafana/plugin-ci-workflows/issues/728)) ([67eaa33](https://github.com/grafana/plugin-ci-workflows/commit/67eaa331597a21ddb3a9cf985c6dd045584f0b98))
* **ci:** fix gatb app name  ([#726](https://github.com/grafana/plugin-ci-workflows/issues/726)) ([9d94d7f](https://github.com/grafana/plugin-ci-workflows/commit/9d94d7f9637307702c1d6e6a5a1ae91e6edc7d0c))
* **ci:** fix gatb app name ([#725](https://github.com/grafana/plugin-ci-workflows/issues/725)) ([ad3ab8c](https://github.com/grafana/plugin-ci-workflows/commit/ad3ab8c42072e87de0453c2a497558aa22afd92a))
* **ci:** gate GCS upload on Playwright success ([#705](https://github.com/grafana/plugin-ci-workflows/issues/705)) ([a9fc9e9](https://github.com/grafana/plugin-ci-workflows/commit/a9fc9e918852bacd6dfec39d1a4aea574df4ae11))
* fix GATB app name in internal release-please workflow ([#733](https://github.com/grafana/plugin-ci-workflows/issues/733)) ([26be0b6](https://github.com/grafana/plugin-ci-workflows/commit/26be0b6b7dd5816354745b315f4d0525eb5d00c3))


### 📝 Documentation

* add EngHub URL to examples that require additional GitHub App permissions ([#718](https://github.com/grafana/plugin-ci-workflows/issues/718)) ([594efe1](https://github.com/grafana/plugin-ci-workflows/commit/594efe1946716c7430252100deb2de946f825ab5))
* improve release-please example and action description ([#710](https://github.com/grafana/plugin-ci-workflows/issues/710)) ([f4af5b2](https://github.com/grafana/plugin-ci-workflows/commit/f4af5b22a36a52882782c308bf482f6e712a0a4a))


### 🤖 Continuous Integrations

* migrate release-please to GATB ([#723](https://github.com/grafana/plugin-ci-workflows/issues/723)) ([bc5feb7](https://github.com/grafana/plugin-ci-workflows/commit/bc5feb734d91fdb7b84b865c6d288082c0c9d52e))


### 🔧 Chores

* **deps:** update dependency plugin-validator to v0.39.3 ([#709](https://github.com/grafana/plugin-ci-workflows/issues/709)) ([7a45217](https://github.com/grafana/plugin-ci-workflows/commit/7a452171fc62a0eb439e96a48e21f8c7bddde1e6))
* **deps:** update peter-evans/create-pull-request action to v8.1.1 ([#697](https://github.com/grafana/plugin-ci-workflows/issues/697)) ([a360005](https://github.com/grafana/plugin-ci-workflows/commit/a3600051f2d4905e72ec273f7330512934e3320e))
* **main:** release plugins-release-please 2.0.0 ([#415](https://github.com/grafana/plugin-ci-workflows/issues/415)) ([660e635](https://github.com/grafana/plugin-ci-workflows/commit/660e635efad32766d8cde97d7500181bf5897c16))
* **main:** release plugins-release-please 2.0.1 ([#734](https://github.com/grafana/plugin-ci-workflows/issues/734)) ([c84b384](https://github.com/grafana/plugin-ci-workflows/commit/c84b38415ccbd59f83c322f4672f90c6c0574cbd))
* **main:** release plugins-version-bump-changelog 2.0.0 ([#414](https://github.com/grafana/plugin-ci-workflows/issues/414)) ([30442d8](https://github.com/grafana/plugin-ci-workflows/commit/30442d8ce84a62cdf704c81c2adf8289778c0121))
* migrate codeowners to @grafana/grafana-catalog ([#716](https://github.com/grafana/plugin-ci-workflows/issues/716)) ([97fa814](https://github.com/grafana/plugin-ci-workflows/commit/97fa814b87b43010b486f081990886c1351e318b))
* update readme team handle to @grafana/grafana-catalog ([#719](https://github.com/grafana/plugin-ci-workflows/issues/719)) ([453e51c](https://github.com/grafana/plugin-ci-workflows/commit/453e51c7bef96e762abdb55264862de0a74ac352))

## [7.3.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v7.3.0...ci-cd-workflows/v7.3.1) (2026-04-24)


### 🐛 Bug Fixes

* **cd:** fix docs publishing failing due to missing rsync ([#691](https://github.com/grafana/plugin-ci-workflows/issues/691)) ([39b29b4](https://github.com/grafana/plugin-ci-workflows/commit/39b29b4c87ac0c59b34cf8e431684a34ca1f25f7))

## [7.3.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v7.2.0...ci-cd-workflows/v7.3.0) (2026-04-24)


### 🎉 Features

* **ci:** Use setup action in playwrite.yml ([#677](https://github.com/grafana/plugin-ci-workflows/issues/677)) ([54785e7](https://github.com/grafana/plugin-ci-workflows/commit/54785e7c064cef43c3b19ec690e837901e945265))


### 🐛 Bug Fixes

* **cd:** fix github auth error in "publish docs" job ([#686](https://github.com/grafana/plugin-ci-workflows/issues/686)) ([90b0bb2](https://github.com/grafana/plugin-ci-workflows/commit/90b0bb22a22d1a481b122f56ff620a792160a119))
* **ci:** increase default artifact retention and allow config ([#674](https://github.com/grafana/plugin-ci-workflows/issues/674)) ([6e7a020](https://github.com/grafana/plugin-ci-workflows/commit/6e7a02080347dbff12d44438068796c0072b9e89))
* fail check-playwright-status on e2e tests timeout ([#676](https://github.com/grafana/plugin-ci-workflows/issues/676)) ([bc53186](https://github.com/grafana/plugin-ci-workflows/commit/bc531869a91c8a041689edc23cdde3a11d927e09))
* **test:** allow hyphenated output keys to be mocked ([#673](https://github.com/grafana/plugin-ci-workflows/issues/673)) ([0a0c6be](https://github.com/grafana/plugin-ci-workflows/commit/0a0c6bec8997ac8ff1ba39a231dc9c419c509f76))
* **tests:** fix setup-node and setup-go act tests ([#678](https://github.com/grafana/plugin-ci-workflows/issues/678)) ([6e77bd8](https://github.com/grafana/plugin-ci-workflows/commit/6e77bd8304e8d14ec0b291216f97dde8a9cd23e3))


### 🔧 Chores

* **deps:** update dependency trufflehog to v3.94.2 ([#675](https://github.com/grafana/plugin-ci-workflows/issues/675)) ([249c66d](https://github.com/grafana/plugin-ci-workflows/commit/249c66dea4da5140978f011eb1367bcba52c9271))
* **deps:** update dependency trufflehog to v3.94.3 ([#684](https://github.com/grafana/plugin-ci-workflows/issues/684)) ([8ae83de](https://github.com/grafana/plugin-ci-workflows/commit/8ae83deb32b0e3291845e454bd6e02065db51dd8))
* **deps:** update step-security/harden-runner action to v2.17.0 ([#685](https://github.com/grafana/plugin-ci-workflows/issues/685)) ([668f015](https://github.com/grafana/plugin-ci-workflows/commit/668f015a48b7f6066c6e0633c554e4c4ada54b45))
* fix release-please paths for ci-cd-workflows component ([#687](https://github.com/grafana/plugin-ci-workflows/issues/687)) ([e1a891f](https://github.com/grafana/plugin-ci-workflows/commit/e1a891f5e92dc9a5a4d27fa742b33927033c605d))
* use go version from go.mod ([#680](https://github.com/grafana/plugin-ci-workflows/issues/680)) ([546f82f](https://github.com/grafana/plugin-ci-workflows/commit/546f82f5bbc7c81ff5e55323be4d73a1a2d92999))

## [7.2.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v7.1.0...ci-cd-workflows/v7.2.0) (2026-04-15)


### 🎉 Features

* **cd:** argo-workflow-slack-mention-trigger-user defaults to false ([#665](https://github.com/grafana/plugin-ci-workflows/issues/665)) ([b1289af](https://github.com/grafana/plugin-ci-workflows/commit/b1289af769d099044d799b236a4f6bfdb01a98a2))
* **ci:** add `playwright-gar-registry` to authente to GAR Docker registry in e2e tests ([#653](https://github.com/grafana/plugin-ci-workflows/issues/653)) ([609c55b](https://github.com/grafana/plugin-ci-workflows/commit/609c55b44b50919fefcb0f9a7ed42149a0e037c4))


### 🐛 Bug Fixes

* **cd:** replace branch usage by commit hash ([#657](https://github.com/grafana/plugin-ci-workflows/issues/657)) ([12762c8](https://github.com/grafana/plugin-ci-workflows/commit/12762c84ee5cfa33ade51ac62c38cc1ecea1c699))
* **cd:** skip latest GCS artifact upload for non-release branches ([#663](https://github.com/grafana/plugin-ci-workflows/issues/663)) ([bb1c5f8](https://github.com/grafana/plugin-ci-workflows/commit/bb1c5f8171839af3329b7dcc22cad9dec23559b7))


### 🔧 Chores

* **deps:** update dependency act to v0.2.87 ([#671](https://github.com/grafana/plugin-ci-workflows/issues/671)) ([e91911c](https://github.com/grafana/plugin-ci-workflows/commit/e91911ca695ed4eda0dc88bd0b5d2ea976e6d676))
* **deps:** update dependency actionlint to v1.7.12 ([#667](https://github.com/grafana/plugin-ci-workflows/issues/667)) ([752f770](https://github.com/grafana/plugin-ci-workflows/commit/752f770d5f32f0b498163f16a5d1b623ae697771))
* **deps:** update dependency mage to v1.17.1 ([#669](https://github.com/grafana/plugin-ci-workflows/issues/669)) ([fc7275f](https://github.com/grafana/plugin-ci-workflows/commit/fc7275f1998e7e0342c6d3ecc9f52f4309449aa5))
* **deps:** update dependency plugin-validator to v0.39.2 ([#664](https://github.com/grafana/plugin-ci-workflows/issues/664)) ([953bb0d](https://github.com/grafana/plugin-ci-workflows/commit/953bb0dcb80dc0e973df244b4b1bb7ba859710a9))
* **deps:** update googleapis/release-please-action action to v4.4.1 ([#666](https://github.com/grafana/plugin-ci-workflows/issues/666)) ([79423d6](https://github.com/grafana/plugin-ci-workflows/commit/79423d674224b48afd5ff81fbe8a2ba5d90c3e5b))
* **deps:** update step-security/harden-runner action to v2.16.1 ([#668](https://github.com/grafana/plugin-ci-workflows/issues/668)) ([e958609](https://github.com/grafana/plugin-ci-workflows/commit/e958609919438316fb91e1530cba8c91c69b7819))

## [7.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v7.0.0...ci-cd-workflows/v7.1.0) (2026-04-10)


### 🎉 Features

* **cd:** add argo-workflows-slack-silent parameter to silence Argo Slack notifications ([#608](https://github.com/grafana/plugin-ci-workflows/issues/608)) ([eb7d1dd](https://github.com/grafana/plugin-ci-workflows/commit/eb7d1ddc074e4c78268cf683ae3e96001f7fc157))
* **cd:** allow mentioning trigger user and extra handles in Argo Slack notifications ([#641](https://github.com/grafana/plugin-ci-workflows/issues/641)) ([d7520ff](https://github.com/grafana/plugin-ci-workflows/commit/d7520ff208a8ab2681ca39201e9cd72f2fafb409))
* **ci:** allow specifying a custom mage target when building the backend ([#651](https://github.com/grafana/plugin-ci-workflows/issues/651)) ([ade016d](https://github.com/grafana/plugin-ci-workflows/commit/ade016db59b29fde40c642214b79b973333f1b7c))
* **ci:** consider "release" event as trusted ([#639](https://github.com/grafana/plugin-ci-workflows/issues/639)) ([de0a247](https://github.com/grafana/plugin-ci-workflows/commit/de0a247aba77975fc2ce327d89c22dd7b614acea))


### ♻️ Code Refactoring

* **security:** change GCOM_TOKEN to be an output rather than a workflow-level env var ([#624](https://github.com/grafana/plugin-ci-workflows/issues/624)) ([e10bfe1](https://github.com/grafana/plugin-ci-workflows/commit/e10bfe191e002355ac00654ba4b7b7dfd6446240))
* **security:** mask and unexport secrets when necessary ([#625](https://github.com/grafana/plugin-ci-workflows/issues/625)) ([54e4c09](https://github.com/grafana/plugin-ci-workflows/commit/54e4c0970bbcb4925dfaed840a92a3a79d4f8d88))


### 🔧 Chores

* **deps:** update actions/cache action to v5.0.4 ([#642](https://github.com/grafana/plugin-ci-workflows/issues/642)) ([9bf555f](https://github.com/grafana/plugin-ci-workflows/commit/9bf555fa8e51759074babd212133911d63ad327d))
* **deps:** update actions/create-github-app-token action to v3 ([#632](https://github.com/grafana/plugin-ci-workflows/issues/632)) ([6ff19d7](https://github.com/grafana/plugin-ci-workflows/commit/6ff19d747fc0f8e1c22828dcec87ddeaef1788e1))
* **deps:** update actions/setup-go action to v6.4.0 ([#643](https://github.com/grafana/plugin-ci-workflows/issues/643)) ([5ec398b](https://github.com/grafana/plugin-ci-workflows/commit/5ec398bd0f7ec1ab3c03c63dfe15f3e016b29acc))
* **deps:** update actions/setup-node action to v6.3.0 ([#609](https://github.com/grafana/plugin-ci-workflows/issues/609)) ([ad3390e](https://github.com/grafana/plugin-ci-workflows/commit/ad3390e35aadd8be6e4d54e203d17a0cd80987c1))
* **deps:** update dependency act to v0.2.85 ([#648](https://github.com/grafana/plugin-ci-workflows/issues/648)) ([0bd6b04](https://github.com/grafana/plugin-ci-workflows/commit/0bd6b04ade710b843f88f71f12f40b1e93e7941c))
* **deps:** update dependency act to v0.2.86 ([#649](https://github.com/grafana/plugin-ci-workflows/issues/649)) ([824fbf3](https://github.com/grafana/plugin-ci-workflows/commit/824fbf3cec03bb168451fa048fd8e76cf399f213))
* **deps:** update dependency golangci-lint to v2.11.2 ([#615](https://github.com/grafana/plugin-ci-workflows/issues/615)) ([cacc155](https://github.com/grafana/plugin-ci-workflows/commit/cacc155d234bb6cb2385261fba7fcf458f3f37c0))
* **deps:** update dependency golangci-lint to v2.11.3 ([#620](https://github.com/grafana/plugin-ci-workflows/issues/620)) ([562df76](https://github.com/grafana/plugin-ci-workflows/commit/562df76c63540750c7f484521d815a2612b78a90))
* **deps:** update dependency golangci-lint to v2.11.4 ([#647](https://github.com/grafana/plugin-ci-workflows/issues/647)) ([289b7df](https://github.com/grafana/plugin-ci-workflows/commit/289b7df2f71cc80c89132a5ecb006b5894bceb57))
* **deps:** update dependency mage to v1.16.0 ([#616](https://github.com/grafana/plugin-ci-workflows/issues/616)) ([af41523](https://github.com/grafana/plugin-ci-workflows/commit/af41523360ec4bd75afb23c433b48e58a250686c))
* **deps:** update dependency mage to v1.17.0 ([#655](https://github.com/grafana/plugin-ci-workflows/issues/655)) ([064ec68](https://github.com/grafana/plugin-ci-workflows/commit/064ec682b01eb8aeb68716a1a30baeddcc136496))
* **deps:** update dependency plugin-validator to v0.38.0 ([#618](https://github.com/grafana/plugin-ci-workflows/issues/618)) ([27cbc36](https://github.com/grafana/plugin-ci-workflows/commit/27cbc36a38fbb893606ae305c88853cad6d0cbdd))
* **deps:** update dependency plugin-validator to v0.38.1 ([#621](https://github.com/grafana/plugin-ci-workflows/issues/621)) ([960f98e](https://github.com/grafana/plugin-ci-workflows/commit/960f98ea72a5716cf0b550e5c63967b7de102c60))
* **deps:** update dependency plugin-validator to v0.38.2 ([#628](https://github.com/grafana/plugin-ci-workflows/issues/628)) ([9063847](https://github.com/grafana/plugin-ci-workflows/commit/9063847bac6ea35265122f7ea6f117230a8e085f))
* **deps:** update dependency plugin-validator to v0.39.0 ([#650](https://github.com/grafana/plugin-ci-workflows/issues/650)) ([3add886](https://github.com/grafana/plugin-ci-workflows/commit/3add886084b35ef166ec6cd3c4f4ffd343b9baaf))
* **deps:** update dependency plugin-validator to v0.39.1 ([#658](https://github.com/grafana/plugin-ci-workflows/issues/658)) ([8d779e5](https://github.com/grafana/plugin-ci-workflows/commit/8d779e5e93551a9eac12f09868f9e8280e2a4fab))
* **deps:** update dependency trufflehog to v3.93.7 ([#611](https://github.com/grafana/plugin-ci-workflows/issues/611)) ([7031cfa](https://github.com/grafana/plugin-ci-workflows/commit/7031cfafbcefa04b236d5c36034efbc943d32ad4))
* **deps:** update dependency trufflehog to v3.93.8 ([#617](https://github.com/grafana/plugin-ci-workflows/issues/617)) ([ae7a0e3](https://github.com/grafana/plugin-ci-workflows/commit/ae7a0e35a5603d2c98942f40acb970b20aca8559))
* **deps:** update dependency trufflehog to v3.94.0 ([#646](https://github.com/grafana/plugin-ci-workflows/issues/646)) ([806fc27](https://github.com/grafana/plugin-ci-workflows/commit/806fc27ec7a000f25a09c21f9fe1c61dfbd70b5d))
* **deps:** update dependency trufflehog to v3.94.1 ([#654](https://github.com/grafana/plugin-ci-workflows/issues/654)) ([3b0704a](https://github.com/grafana/plugin-ci-workflows/commit/3b0704a8b760449a116137a2e98455b38dd5bc47))
* **deps:** update pnpm/action-setup action to v4.3.0 ([#622](https://github.com/grafana/plugin-ci-workflows/issues/622)) ([b663db6](https://github.com/grafana/plugin-ci-workflows/commit/b663db61bb9ea48a6a84f442b85ac0fe34b2550c))
* **deps:** update pnpm/action-setup action to v5 ([#644](https://github.com/grafana/plugin-ci-workflows/issues/644)) ([08ce291](https://github.com/grafana/plugin-ci-workflows/commit/08ce29176aab22f8e41374d4d24d7209c2da0c53))
* **deps:** update softprops/action-gh-release action to v2.6.1 ([#633](https://github.com/grafana/plugin-ci-workflows/issues/633)) ([e2794e5](https://github.com/grafana/plugin-ci-workflows/commit/e2794e5a4c0ad6cd8db42bb76138a3f34e15270a))
* **deps:** update step-security/harden-runner action to v2.15.1 ([#614](https://github.com/grafana/plugin-ci-workflows/issues/614)) ([d3e262a](https://github.com/grafana/plugin-ci-workflows/commit/d3e262a88a5fd2b36aab8fcfed65d873ec022755))
* **deps:** update step-security/harden-runner action to v2.16.0 ([#634](https://github.com/grafana/plugin-ci-workflows/issues/634)) ([e5f674e](https://github.com/grafana/plugin-ci-workflows/commit/e5f674ee0d55d016b913883f7f6a49a0d9ddb919))

## [7.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v6.1.1...ci-cd-workflows/v7.0.0) (2026-03-16)


### ⚠ BREAKING CHANGES

* **deps:** remove "v" prefix from mage-version input ([#576](https://github.com/grafana/plugin-ci-workflows/issues/576))

### 🎉 Features

* **cd:** argo: support per-environment auto-approval durations, add input to deploy only to prod when targeting prod (rather than all envs) ([#544](https://github.com/grafana/plugin-ci-workflows/issues/544)) ([07d2504](https://github.com/grafana/plugin-ci-workflows/commit/07d25041deb4a00813685550ae7fa873f4e2bdff))
* **plugin-validator:** provide a better default plugin-validator config ([#600](https://github.com/grafana/plugin-ci-workflows/issues/600)) ([2a407c4](https://github.com/grafana/plugin-ci-workflows/commit/2a407c4dad85dcc4b32b6ea33c8a8add091f1b8a))


### 🐛 Bug Fixes

* remove gcs artifact exists step ([#590](https://github.com/grafana/plugin-ci-workflows/issues/590)) ([264b037](https://github.com/grafana/plugin-ci-workflows/commit/264b037fc27f296d3168238821543fcbc44d2f28))


### 🔧 Chores

* **deps:** remove "v" prefix from mage-version input ([#576](https://github.com/grafana/plugin-ci-workflows/issues/576)) ([093ef76](https://github.com/grafana/plugin-ci-workflows/commit/093ef76b792e1f0d19cb235af18a5e92497b1c5e))
* **deps:** update actions/attest-build-provenance action to v4 ([#597](https://github.com/grafana/plugin-ci-workflows/issues/597)) ([d41630f](https://github.com/grafana/plugin-ci-workflows/commit/d41630f33fbb92aad6347d814d2e42fc9c424127))
* **deps:** update actions/attest-build-provenance action to v4.1.0 ([#604](https://github.com/grafana/plugin-ci-workflows/issues/604)) ([847aaf6](https://github.com/grafana/plugin-ci-workflows/commit/847aaf6f895bf002cdfbf646ecf3415a0332e403))
* **deps:** update actions/setup-go action to v6.3.0 ([#596](https://github.com/grafana/plugin-ci-workflows/issues/596)) ([b5d1276](https://github.com/grafana/plugin-ci-workflows/commit/b5d1276eee6801186f5ed52490702ef1be53b9a8))
* **deps:** update dependency actionlint to v1.7.11 ([#578](https://github.com/grafana/plugin-ci-workflows/issues/578)) ([35f5b60](https://github.com/grafana/plugin-ci-workflows/commit/35f5b603f4ecd88e59e92399c81f7eb518f8663a))
* **deps:** update dependency golangci-lint to v2.10.1 ([#584](https://github.com/grafana/plugin-ci-workflows/issues/584)) ([e6e0e96](https://github.com/grafana/plugin-ci-workflows/commit/e6e0e96b10950992e970a96f3156be1f0f14b800))
* **deps:** update dependency trufflehog to v3.93.4 ([#586](https://github.com/grafana/plugin-ci-workflows/issues/586)) ([97dbc0b](https://github.com/grafana/plugin-ci-workflows/commit/97dbc0b7aac58c84b52e54a96919d163f0373d8c))
* **deps:** update dependency trufflehog to v3.93.5 ([#603](https://github.com/grafana/plugin-ci-workflows/issues/603)) ([3ece790](https://github.com/grafana/plugin-ci-workflows/commit/3ece7907683b9882be6fae57e26ab2934e070dde))
* **deps:** update dependency trufflehog to v3.93.6 ([#606](https://github.com/grafana/plugin-ci-workflows/issues/606)) ([bc2067b](https://github.com/grafana/plugin-ci-workflows/commit/bc2067be793dedc276ca7e5532746391650bd3d7))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v1.3.1 ([#587](https://github.com/grafana/plugin-ci-workflows/issues/587)) ([331d439](https://github.com/grafana/plugin-ci-workflows/commit/331d439bf063c73583d6aa9d094d971bdbf1ae46))
* **deps:** update grafana/shared-workflows/trigger-argo-workflow action to v1.2.2 ([#585](https://github.com/grafana/plugin-ci-workflows/issues/585)) ([60f35d3](https://github.com/grafana/plugin-ci-workflows/commit/60f35d3b7acb02e083a0cf6d7d120ce6cf48cf01))
* **deps:** update step-security/harden-runner action to v2.15.0 ([#595](https://github.com/grafana/plugin-ci-workflows/issues/595)) ([1783a6d](https://github.com/grafana/plugin-ci-workflows/commit/1783a6dc6b432e6af7b829f17ef2a9e9de46a2db))

## [6.1.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v6.1.0...ci-cd-workflows/v6.1.1) (2026-02-27)


### 🐛 Bug Fixes

* **ci:** fix plugin-validator failing with non-standard frontend build tooling error ([#564](https://github.com/grafana/plugin-ci-workflows/issues/564)) ([fc2c645](https://github.com/grafana/plugin-ci-workflows/commit/fc2c645f30e790e8c62c2b1518c910e067534daf))


### ✅ Tests

* **act:** add cd deployment logic tests ([#509](https://github.com/grafana/plugin-ci-workflows/issues/509)) ([2ca4b67](https://github.com/grafana/plugin-ci-workflows/commit/2ca4b6712464dc247e5df6c63446d1463886eeef))
* add tests for workflows consistency ([#568](https://github.com/grafana/plugin-ci-workflows/issues/568)) ([3de0393](https://github.com/grafana/plugin-ci-workflows/commit/3de0393f1a56cf66111235ac7e55c9afb714dfa3))


### 🔧 Chores

* **act:** remove DO-NOT-USE-gcom-api-url and use workflow mutator instead ([#548](https://github.com/grafana/plugin-ci-workflows/issues/548)) ([52bd8cf](https://github.com/grafana/plugin-ci-workflows/commit/52bd8cf7041e89dd783e07eb000a412d792e8b5f))
* **act:** run act tests when actions or cd workflow change ([#526](https://github.com/grafana/plugin-ci-workflows/issues/526)) ([9d2b383](https://github.com/grafana/plugin-ci-workflows/commit/9d2b3834750af239935a2de9a8a9fb081e2daa66))
* bumping e2e version package ([#546](https://github.com/grafana/plugin-ci-workflows/issues/546)) ([95d139e](https://github.com/grafana/plugin-ci-workflows/commit/95d139ed9b7380bbbcc05f2f4aa39929616654d5))
* **ci:** pin plugin-validator to 0.37.1 rather than using the latest version from main ([#566](https://github.com/grafana/plugin-ci-workflows/issues/566)) ([cf1d120](https://github.com/grafana/plugin-ci-workflows/commit/cf1d120eb6e85205f97c7a438ccc56abdaf78d74))
* **deps:** configure renovate for nektos/act ([#550](https://github.com/grafana/plugin-ci-workflows/issues/550)) ([cf54bbf](https://github.com/grafana/plugin-ci-workflows/commit/cf54bbfd424bda47a74fe982941b1c7d1888a1c8))
* **deps:** update actions/attest-build-provenance action to v3.2.0 ([#555](https://github.com/grafana/plugin-ci-workflows/issues/555)) ([cf43518](https://github.com/grafana/plugin-ci-workflows/commit/cf43518427dd8275e25abf71f6e9921df7e76847))
* **deps:** update actions/cache action to v5.0.2 ([#543](https://github.com/grafana/plugin-ci-workflows/issues/543)) ([fedc555](https://github.com/grafana/plugin-ci-workflows/commit/fedc5555116de0767ebc8d0a253d0425bcef2c9c))
* **deps:** update actions/cache action to v5.0.3 ([#557](https://github.com/grafana/plugin-ci-workflows/issues/557)) ([3a8eba4](https://github.com/grafana/plugin-ci-workflows/commit/3a8eba427009f976716fd74b8495ebd04cdd26da))
* **deps:** update actions/checkout action to v6.0.2 ([#529](https://github.com/grafana/plugin-ci-workflows/issues/529)) ([352ce11](https://github.com/grafana/plugin-ci-workflows/commit/352ce11438654fcca4c009130595750fa979903c))
* **deps:** update actions/setup-go action to v6.2.0 ([#540](https://github.com/grafana/plugin-ci-workflows/issues/540)) ([6af0e79](https://github.com/grafana/plugin-ci-workflows/commit/6af0e79c9eb8e87fe8a92f42c9f14bdf852ec0cc))
* **deps:** update actions/setup-node action to v6.2.0 ([#541](https://github.com/grafana/plugin-ci-workflows/issues/541)) ([e029b6b](https://github.com/grafana/plugin-ci-workflows/commit/e029b6bbaf6d21a26f87b07d4d0e668889905482))
* **deps:** update dependency act to v0.2.84 ([#560](https://github.com/grafana/plugin-ci-workflows/issues/560)) ([a1bcdf9](https://github.com/grafana/plugin-ci-workflows/commit/a1bcdf95114d051369145f26227f949a28ac129d))
* **deps:** update dependency actionlint to v1.7.10 ([#561](https://github.com/grafana/plugin-ci-workflows/issues/561)) ([6d8b6a2](https://github.com/grafana/plugin-ci-workflows/commit/6d8b6a2420d65f871f6de009306d7b67babc956a))
* **deps:** update dependency golangci-lint to v2.8.0 ([#562](https://github.com/grafana/plugin-ci-workflows/issues/562)) ([d5db4fc](https://github.com/grafana/plugin-ci-workflows/commit/d5db4fcd8012169e224a0e714014cb8a560c3bc0))
* **deps:** update dependency golangci-lint to v2.9.0 ([#575](https://github.com/grafana/plugin-ci-workflows/issues/575)) ([16aa7b7](https://github.com/grafana/plugin-ci-workflows/commit/16aa7b7c82e6a0519e81c390ebfda923a7130d40))
* **deps:** update dependency trufflehog to v3.92.5 ([#563](https://github.com/grafana/plugin-ci-workflows/issues/563)) ([9bdb106](https://github.com/grafana/plugin-ci-workflows/commit/9bdb106fccdbf79a962b822639423580dff73d7d))
* **deps:** update dependency trufflehog to v3.93.0 ([#569](https://github.com/grafana/plugin-ci-workflows/issues/569)) ([c9ff19d](https://github.com/grafana/plugin-ci-workflows/commit/c9ff19da10a8d60bac78acd33f3698e2d653c23d))
* **deps:** update dependency trufflehog to v3.93.1 ([#571](https://github.com/grafana/plugin-ci-workflows/issues/571)) ([7c9c73d](https://github.com/grafana/plugin-ci-workflows/commit/7c9c73d1d207f588972b6ffb25ca40ae4174630e))
* **deps:** update dependency trufflehog to v3.93.3 ([#574](https://github.com/grafana/plugin-ci-workflows/issues/574)) ([109184c](https://github.com/grafana/plugin-ci-workflows/commit/109184c141098af1eca585ffbba148884f1e71c5))
* **deps:** update peter-evans/create-pull-request action to v8.1.0 ([#545](https://github.com/grafana/plugin-ci-workflows/issues/545)) ([de45ad3](https://github.com/grafana/plugin-ci-workflows/commit/de45ad347da9d2cfc3fc7d82f29397286750f19a))
* **deps:** update step-security/harden-runner action to v2.14.1 ([#552](https://github.com/grafana/plugin-ci-workflows/issues/552)) ([27c6a06](https://github.com/grafana/plugin-ci-workflows/commit/27c6a06cf3eabaa232d34992f2e857c7c24c66ea))
* **deps:** update step-security/harden-runner action to v2.14.2 ([#572](https://github.com/grafana/plugin-ci-workflows/issues/572)) ([64ef0b5](https://github.com/grafana/plugin-ci-workflows/commit/64ef0b5af4928ca975f07bd879cd5f16b1526244))
* **renovate:** handle default go, node and tooling versions in workflows via renovate ([#533](https://github.com/grafana/plugin-ci-workflows/issues/533)) ([e8bea40](https://github.com/grafana/plugin-ci-workflows/commit/e8bea408ad660987d02b57a82236021fd8e3a79d))

## [6.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v6.0.0...ci-cd-workflows/v6.1.0) (2026-01-22)


### 🎉 Features

* **cd:** export ci outputs in cd job ([#518](https://github.com/grafana/plugin-ci-workflows/issues/518)) ([ce2d1bb](https://github.com/grafana/plugin-ci-workflows/commit/ce2d1bb8737d7fef78d2c3e7889907b3e34df36b))

## [6.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v5.1.0...ci-cd-workflows/v6.0.0) (2026-01-19)


### ⚠ BREAKING CHANGES

* **playwright:** remove version and image arguments ([#507](https://github.com/grafana/plugin-ci-workflows/issues/507))
* **cd:** allow releasing to prod from non-main branches ([#378](https://github.com/grafana/plugin-ci-workflows/issues/378))

### 🎉 Features

* **cd:** allow releasing to prod from non-main branches ([#378](https://github.com/grafana/plugin-ci-workflows/issues/378)) ([e1cf5f6](https://github.com/grafana/plugin-ci-workflows/commit/e1cf5f6083704fd837f4ec11761dd397b74f0929))
* **ci:** add warning when ci and cd workflows are not on the same reference ([#492](https://github.com/grafana/plugin-ci-workflows/issues/492)) ([4e9ca04](https://github.com/grafana/plugin-ci-workflows/commit/4e9ca04ed0b13a33baf41d6cd53ce6fedb8cf683))
* **ci:** support react image in e2e matrix ([#496](https://github.com/grafana/plugin-ci-workflows/issues/496)) ([6d8cb8c](https://github.com/grafana/plugin-ci-workflows/commit/6d8cb8c5240cc11619c221beb201ee07e5ee855c))
* **playwright:** remove version and image arguments ([#507](https://github.com/grafana/plugin-ci-workflows/issues/507)) ([f70e822](https://github.com/grafana/plugin-ci-workflows/commit/f70e82266068fbe7cdfa97a5120d4e616ab1275f))


### ✅ Tests

* **act:** add gcom mock, cd.yml changes for testing ([#501](https://github.com/grafana/plugin-ci-workflows/issues/501)) ([e3f1779](https://github.com/grafana/plugin-ci-workflows/commit/e3f1779be66d8a2c7051adb0a42beb73184c5bea))
* **act:** fix validator tests ([#506](https://github.com/grafana/plugin-ci-workflows/issues/506)) ([3c93dda](https://github.com/grafana/plugin-ci-workflows/commit/3c93dda78df9f6ac587e2c7e116ac7b1e04627a3))


### 🔧 Chores

* **ci:** run golangci-lint on internal go packages ([#485](https://github.com/grafana/plugin-ci-workflows/issues/485)) ([303148f](https://github.com/grafana/plugin-ci-workflows/commit/303148fcc64f3ecbca42d2eda4142dceafa2296b))
* **deps:** update actions/attest-build-provenance action to v3.1.0 ([#484](https://github.com/grafana/plugin-ci-workflows/issues/484)) ([ba9c56e](https://github.com/grafana/plugin-ci-workflows/commit/ba9c56e2992bc28da40bce896349d7122c03e3f1))
* **deps:** update actions/cache action to v5 ([#481](https://github.com/grafana/plugin-ci-workflows/issues/481)) ([3eaee5a](https://github.com/grafana/plugin-ci-workflows/commit/3eaee5a68d81c66037d8ba723d4070cb0e1be850))
* **deps:** update stefanzweifel/git-auto-commit-action action to v7.1.0 ([#483](https://github.com/grafana/plugin-ci-workflows/issues/483)) ([f9a22aa](https://github.com/grafana/plugin-ci-workflows/commit/f9a22aa89487aa54a299a0c3b1e59e0832b7a0b9))
* **deps:** update step-security/harden-runner action to v2.14.0 ([#477](https://github.com/grafana/plugin-ci-workflows/issues/477)) ([cdab179](https://github.com/grafana/plugin-ci-workflows/commit/cdab179fe05abb011a6b236c45426d4c6004f8af))

## [5.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v5.0.0...ci-cd-workflows/v5.1.0) (2026-01-07)


### 🎉 Features

* **ci:** setup Go version from go.mod if possible ([#465](https://github.com/grafana/plugin-ci-workflows/issues/465)) ([5d5ab0a](https://github.com/grafana/plugin-ci-workflows/commit/5d5ab0a5fddf3b9ab538e5207a996d1fee8f908a))


### 🐛 Bug Fixes

* **tests:** fix act checkout in pull_request events ([#463](https://github.com/grafana/plugin-ci-workflows/issues/463)) ([56388a7](https://github.com/grafana/plugin-ci-workflows/commit/56388a7772a3a4f35fe67f54b77598a38ad30d9c))


### ⚡ Performance Improvements

* **ci:** cache mage, Trufflehog and golangci-lint binaries ([#467](https://github.com/grafana/plugin-ci-workflows/issues/467)) ([b736834](https://github.com/grafana/plugin-ci-workflows/commit/b73683467666c8a40cf2f475bec1ccfa77142d3a))


### ✅ Tests

* **act:** add plugin-validator tests ([#457](https://github.com/grafana/plugin-ci-workflows/issues/457)) ([82db8bf](https://github.com/grafana/plugin-ci-workflows/commit/82db8bf61eeea38e68bad0d74262676f0cf6237d))


### 🔧 Chores

* **deps:** update actions/create-github-app-token action to v2.2.1 ([#475](https://github.com/grafana/plugin-ci-workflows/issues/475)) ([eeaa07a](https://github.com/grafana/plugin-ci-workflows/commit/eeaa07abac7139e34586f25eba499b819d6b09ea))
* **deps:** update actions/setup-node action to v6 ([#362](https://github.com/grafana/plugin-ci-workflows/issues/362)) ([69022ab](https://github.com/grafana/plugin-ci-workflows/commit/69022ab90ecdfe03890fa825bb3337d9625aac4f))
* **deps:** update peter-evans/create-pull-request action to v8 ([#478](https://github.com/grafana/plugin-ci-workflows/issues/478)) ([8f4d6ea](https://github.com/grafana/plugin-ci-workflows/commit/8f4d6ea8d1cf3dbe4c7fffd951765b3ec40a0f53))
* **main:** release plugins-frontend-e2e-against-stack 1.0.1 ([#432](https://github.com/grafana/plugin-ci-workflows/issues/432)) ([d3ca365](https://github.com/grafana/plugin-ci-workflows/commit/d3ca3655e308cd68c085f42910760aa01e726b44))

## [5.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v4.3.0...ci-cd-workflows/v5.0.0) (2025-12-17)


### ⚠ BREAKING CHANGES

* **ci:** `universal-zip-url-*` outputs are now URLs rather than paths
* **deps:** Update default Node version to 24 LTS
* **deps:** Update default golangci-lint version to 2.7.2
* **deps:** Update default Go version to 1.25
* **ci:** use pm-detect to understand nodejs package manager ([#204](https://github.com/grafana/plugin-ci-workflows/issues/204))

### 🎉 Features

* **ci:** use pm-detect to understand nodejs package manager ([#204](https://github.com/grafana/plugin-ci-workflows/issues/204)) ([e739fbe](https://github.com/grafana/plugin-ci-workflows/commit/e739fbe50419be210cc2577abf54bfe6bf31903d))


### 🐛 Bug Fixes

* **ci:** `universal-zip-url-*` outputs are now URLs rather than paths ([b5e3ec2](https://github.com/grafana/plugin-ci-workflows/commit/b5e3ec296c7478c55c2c5a826f7c23b2b805463b))
* **ci:** do not copy backend into the "dist" folder ([b5e3ec2](https://github.com/grafana/plugin-ci-workflows/commit/b5e3ec296c7478c55c2c5a826f7c23b2b805463b))
* use local exec for playwright test ([#451](https://github.com/grafana/plugin-ci-workflows/issues/451)) ([b27d62d](https://github.com/grafana/plugin-ci-workflows/commit/b27d62de5de920e3a1755b645f02a515b4c9535d))


### ✅ Tests

* **act:** add pre-generated dist mockdata for test plugins ([#417](https://github.com/grafana/plugin-ci-workflows/issues/417)) ([cb33db6](https://github.com/grafana/plugin-ci-workflows/commit/cb33db657c080f4a5d60c6ac5edbfe67fec25f30))
* add concurrency to pr-checks-test-ci workflow ([630b056](https://github.com/grafana/plugin-ci-workflows/commit/630b0567a932b5c1595d7fee1db70dd7cb1ba746))
* pin actions in pr-checks-test-ci workflow ([630b056](https://github.com/grafana/plugin-ci-workflows/commit/630b0567a932b5c1595d7fee1db70dd7cb1ba746))
* run smoke tests with act ([#389](https://github.com/grafana/plugin-ci-workflows/issues/389)) ([0f2f7c6](https://github.com/grafana/plugin-ci-workflows/commit/0f2f7c6fc427418a4367065129b398fae3e16831))
* use local repository for release please manifest tag when running act ([630b056](https://github.com/grafana/plugin-ci-workflows/commit/630b0567a932b5c1595d7fee1db70dd7cb1ba746))


### 🔧 Chores

* build and package plugin in its directory, better support for artifact prefix ([#438](https://github.com/grafana/plugin-ci-workflows/issues/438)) ([dbbcc52](https://github.com/grafana/plugin-ci-workflows/commit/dbbcc5276e91ee2be918cc9de9792f07b72deb50))
* **deps:** update actions/checkout action to v5.0.1 ([#413](https://github.com/grafana/plugin-ci-workflows/issues/413)) ([8c591cd](https://github.com/grafana/plugin-ci-workflows/commit/8c591cdfe41c0ead6a235dcdb51f5e74af15642d))
* **deps:** update actions/checkout action to v6 ([#437](https://github.com/grafana/plugin-ci-workflows/issues/437)) ([949a63c](https://github.com/grafana/plugin-ci-workflows/commit/949a63c075e5e00352872d5447919635da59c2f2))
* **deps:** update actions/checkout action to v6.0.1 ([#455](https://github.com/grafana/plugin-ci-workflows/issues/455)) ([aec5016](https://github.com/grafana/plugin-ci-workflows/commit/aec5016c9a2acddc606cb728b5abfbc53eebe6e3))
* **deps:** update actions/create-github-app-token action to v2.2.0 ([#435](https://github.com/grafana/plugin-ci-workflows/issues/435)) ([5b2407c](https://github.com/grafana/plugin-ci-workflows/commit/5b2407c17df02b33f6c4ff83de1ec363d4f44fe7))
* **deps:** update actions/setup-go action to v6.1.0 ([#436](https://github.com/grafana/plugin-ci-workflows/issues/436)) ([5f5e089](https://github.com/grafana/plugin-ci-workflows/commit/5f5e0894940c7ebcd5f0492c0cc7ead07ce0cd84))
* **deps:** Update default Go version to 1.25 ([b1f1b22](https://github.com/grafana/plugin-ci-workflows/commit/b1f1b2282f0c3d7900adc515aada375ba1ef7c45))
* **deps:** Update default golangci-lint version to 2.7.2 ([b1f1b22](https://github.com/grafana/plugin-ci-workflows/commit/b1f1b2282f0c3d7900adc515aada375ba1ef7c45))
* **deps:** Update default Node version to 24 LTS ([b1f1b22](https://github.com/grafana/plugin-ci-workflows/commit/b1f1b2282f0c3d7900adc515aada375ba1ef7c45))
* **deps:** update grafana/shared-workflows/trigger-argo-workflow action to v1.2.1 ([#433](https://github.com/grafana/plugin-ci-workflows/issues/433)) ([6c260c0](https://github.com/grafana/plugin-ci-workflows/commit/6c260c01bda5a3f3b4ae0aa46e54937d1acaaf5a))
* **deps:** update peter-evans/create-pull-request action to v7.0.9 ([#434](https://github.com/grafana/plugin-ci-workflows/issues/434)) ([55c4108](https://github.com/grafana/plugin-ci-workflows/commit/55c4108fe05536f88f323434025fe5332f2f3652))
* **deps:** update pnpm/action-setup action to v4.2.0 ([#450](https://github.com/grafana/plugin-ci-workflows/issues/450)) ([5fbf8e6](https://github.com/grafana/plugin-ci-workflows/commit/5fbf8e65a1b34e114507ad501fceff69f9818c8f))
* **deps:** update softprops/action-gh-release action to v2.5.0 ([#452](https://github.com/grafana/plugin-ci-workflows/issues/452)) ([48548e8](https://github.com/grafana/plugin-ci-workflows/commit/48548e8674b4543e59af0d4da4025e35b3d858f1))
* **deps:** update step-security/harden-runner action to v2.13.3 ([#456](https://github.com/grafana/plugin-ci-workflows/issues/456)) ([fccf74b](https://github.com/grafana/plugin-ci-workflows/commit/fccf74bf9e1223cc0ab9b0d084662850cd7d4b92))
* **main:** release plugins-frontend-e2e-against-stack 1.0.0 ([#430](https://github.com/grafana/plugin-ci-workflows/issues/430)) ([6443ba2](https://github.com/grafana/plugin-ci-workflows/commit/6443ba2a59ec8d75208cc5c04a0e47eedcda583d))

## [4.3.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v4.2.0...ci-cd-workflows/v4.3.0) (2025-11-26)


### 🎉 Features

* add a more user-friendly error when pinning plugin-ci-workflows to a commit hash ([f2c945a](https://github.com/grafana/plugin-ci-workflows/commit/f2c945af2f13d37c5ebfa544b549f09fd01c56c1))
* block workflow if pinned to a commit hash rather than a tag/branch reference ([f2c945a](https://github.com/grafana/plugin-ci-workflows/commit/f2c945af2f13d37c5ebfa544b549f09fd01c56c1))


### 🐛 Bug Fixes

* trust grafana-plugins-platform-bot[bot] ([#404](https://github.com/grafana/plugin-ci-workflows/issues/404)) ([dc5bcf5](https://github.com/grafana/plugin-ci-workflows/commit/dc5bcf59949e3a962289aaa43badf3f39f536de3))


### 🔧 Chores

* add ACTIONLINT_VERSION to simplify actionlint version bumps ([f422460](https://github.com/grafana/plugin-ci-workflows/commit/f42246017310591f720cd9f250037b90052b88bc))
* add concurrency to actionlint job ([f422460](https://github.com/grafana/plugin-ci-workflows/commit/f42246017310591f720cd9f250037b90052b88bc))
* changed warning message for rolling release channel detection ([f2c945a](https://github.com/grafana/plugin-ci-workflows/commit/f2c945af2f13d37c5ebfa544b549f09fd01c56c1))

## [4.2.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v4.1.0...ci-cd-workflows/v4.2.0) (2025-11-24)


### 🎉 Features

* run plugin-validator as part of CI (opt-in) ([#366](https://github.com/grafana/plugin-ci-workflows/issues/366)) ([3456883](https://github.com/grafana/plugin-ci-workflows/commit/34568839361b8e990d500e52beba150640934b95))


### 🐛 Bug Fixes

* allow dependabot and renovate to access Vault ([#381](https://github.com/grafana/plugin-ci-workflows/issues/381)) ([0e62f4d](https://github.com/grafana/plugin-ci-workflows/commit/0e62f4de4c8e4921de802cc9a70b24f616bd4f87))
* fix check-for-rolling-releases running twice when running cd workflow ([#383](https://github.com/grafana/plugin-ci-workflows/issues/383)) ([54da033](https://github.com/grafana/plugin-ci-workflows/commit/54da033a19ff10c1557f99ca6371cfae266b8d4c))
* only trust renovate and dependabot rather than all bots ([#392](https://github.com/grafana/plugin-ci-workflows/issues/392)) ([45b9f89](https://github.com/grafana/plugin-ci-workflows/commit/45b9f892824a2bec7eb2ecf6e90692b68ce09b12))


### 🔧 Chores

* add job for smoke tests matrix check and pr checks refactoring ([#386](https://github.com/grafana/plugin-ci-workflows/issues/386)) ([80ce38a](https://github.com/grafana/plugin-ci-workflows/commit/80ce38ab114e7ecc15486247dc1657efa3069376))
* **deps:** bump default Trufflehog version to v3.91.0 ([#384](https://github.com/grafana/plugin-ci-workflows/issues/384)) ([431b333](https://github.com/grafana/plugin-ci-workflows/commit/431b33329dc0b8fb542f8330145d229bd1dc5048))
* **deps:** update github artifact actions (major) ([#375](https://github.com/grafana/plugin-ci-workflows/issues/375)) ([0662937](https://github.com/grafana/plugin-ci-workflows/commit/0662937faaa02b98a54172eaee702533b502514f))
* **deps:** update googleapis/release-please-action action to v4.4.0 ([#374](https://github.com/grafana/plugin-ci-workflows/issues/374)) ([5f3d206](https://github.com/grafana/plugin-ci-workflows/commit/5f3d206183ce3d29f184219d30bd990a36138b3f))
* **deps:** update softprops/action-gh-release action to v2.4.2 ([#393](https://github.com/grafana/plugin-ci-workflows/issues/393)) ([3a6ced2](https://github.com/grafana/plugin-ci-workflows/commit/3a6ced2f38434c7d293258d7dbefa4cd7e9ef03a))
* **deps:** update step-security/harden-runner action to v2.13.2 ([#388](https://github.com/grafana/plugin-ci-workflows/issues/388)) ([3cc38b2](https://github.com/grafana/plugin-ci-workflows/commit/3cc38b22fd5bf56864555315a623c6040d7c493b))
* **main:** release plugins-release-please 1.0.1 ([#376](https://github.com/grafana/plugin-ci-workflows/issues/376)) ([80407d0](https://github.com/grafana/plugin-ci-workflows/commit/80407d0289c509581f86bd8f55b82dbf7237fc1b))
* switch GitHub Actions runners to arm64 ([#382](https://github.com/grafana/plugin-ci-workflows/issues/382)) ([38c232b](https://github.com/grafana/plugin-ci-workflows/commit/38c232ba18e13df42cba513fff2e90098a7f9156))

## [4.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v4.0.0...ci-cd-workflows/v4.1.0) (2025-11-04)


### 🎉 Features

* add warning message when using rolling releases channel (`[@main](https://github.com/main)`) ([#365](https://github.com/grafana/plugin-ci-workflows/issues/365)) ([e3a460d](https://github.com/grafana/plugin-ci-workflows/commit/e3a460d2760d04069db3046d557f7174fa5151bd))


### 🐛 Bug Fixes

* fail when plugin version exceeds 190 chars ([#368](https://github.com/grafana/plugin-ci-workflows/issues/368)) ([a75ba23](https://github.com/grafana/plugin-ci-workflows/commit/a75ba23f00686932691dd82b64ae6eca15f9b69e))


### 🔧 Chores

* **main:** release plugins-publish-publish 2.0.1 ([#371](https://github.com/grafana/plugin-ci-workflows/issues/371)) ([82366d7](https://github.com/grafana/plugin-ci-workflows/commit/82366d73b461d28a73a14fd360798a39425fb6ef))

## [4.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v3.2.0...ci-cd-workflows/v4.0.0) (2025-11-03)


### ⚠ BREAKING CHANGES

* move unexported actions to `internal` folder ([#338](https://github.com/grafana/plugin-ci-workflows/issues/338))

### 🎉 Features

* adding a non-required input called signature-type ([#356](https://github.com/grafana/plugin-ci-workflows/issues/356)) ([4c800de](https://github.com/grafana/plugin-ci-workflows/commit/4c800dee4b72ceff1816693f74c22fd557be27c4))


### ♻️ Code Refactoring

* move unexported actions to `internal` folder ([#338](https://github.com/grafana/plugin-ci-workflows/issues/338)) ([46a32e8](https://github.com/grafana/plugin-ci-workflows/commit/46a32e8d3c688e39345a945ca835d636e0e5c9a4))


### 🔧 Chores

* **deps:** update softprops/action-gh-release action to v2.4.1 ([#359](https://github.com/grafana/plugin-ci-workflows/issues/359)) ([f48c11a](https://github.com/grafana/plugin-ci-workflows/commit/f48c11a872a3d36624007f2bfad11d8278caeb0a))
* **deps:** update stefanzweifel/git-auto-commit-action action to v7 ([#361](https://github.com/grafana/plugin-ci-workflows/issues/361)) ([50034ea](https://github.com/grafana/plugin-ci-workflows/commit/50034eabfee9faa714b55ef3aacbd8f1c448cd1f))
* **main:** release plugins-release-please 1.0.0 ([#357](https://github.com/grafana/plugin-ci-workflows/issues/357)) ([cdbd54b](https://github.com/grafana/plugin-ci-workflows/commit/cdbd54b803f39ed605a3b2d33c2590a045aee2e0))

## [3.2.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v3.1.0...ci-cd-workflows/v3.2.0) (2025-10-14)


### 🎉 Features

* add cd summary step ([#341](https://github.com/grafana/plugin-ci-workflows/issues/341)) ([cd77b4a](https://github.com/grafana/plugin-ci-workflows/commit/cd77b4afd8da3c583bea1cd2fd7532b75539ce6a))
* add smoke tests for the shared ci workflow ([#339](https://github.com/grafana/plugin-ci-workflows/issues/339)) ([f9eb48d](https://github.com/grafana/plugin-ci-workflows/commit/f9eb48d55720c5fb85db6fc6550633df266914c5))
* **cd:** add "staging" as an alias for "ops" for plugins publishing and Argo workflow trigger ([#314](https://github.com/grafana/plugin-ci-workflows/issues/314)) ([bdb0e12](https://github.com/grafana/plugin-ci-workflows/commit/bdb0e125d3a794aad6dd5fd1bdca16aff6a0ff18))


### 🐛 Bug Fixes

* **ci:** allow-unsigned package creation on 'none' environment ([#350](https://github.com/grafana/plugin-ci-workflows/issues/350)) ([c6d400a](https://github.com/grafana/plugin-ci-workflows/commit/c6d400a3580f951415a2fdf5f3f416749901b038))
* **release-please:** update only relevant examples when releasing new versions ([#333](https://github.com/grafana/plugin-ci-workflows/issues/333)) ([38cad01](https://github.com/grafana/plugin-ci-workflows/commit/38cad01cf7feacb644800727cde71b4e6344d82b))


### 🔧 Chores

* **deps:** update actions/cache action to v4.3.0 ([#349](https://github.com/grafana/plugin-ci-workflows/issues/349)) ([56fb09d](https://github.com/grafana/plugin-ci-workflows/commit/56fb09d71994c7b81bcec7f3af32dafc49ddd5e6))
* **main:** release plugins-change-plugin-scope 1.0.0 ([#345](https://github.com/grafana/plugin-ci-workflows/issues/345)) ([538ce0a](https://github.com/grafana/plugin-ci-workflows/commit/538ce0ab29faff8d933d1d24d91bc434fa1f5747))
* **main:** release plugins-publish-publish 1.2.0 ([#324](https://github.com/grafana/plugin-ci-workflows/issues/324)) ([b8016e8](https://github.com/grafana/plugin-ci-workflows/commit/b8016e870b0bcc0bd894757b05d391be92d06fcc))
* **main:** release plugins-publish-publish 2.0.0 ([#347](https://github.com/grafana/plugin-ci-workflows/issues/347)) ([3e071f5](https://github.com/grafana/plugin-ci-workflows/commit/3e071f5c9c3076f7a4ea70623a7175778f278b0a))
* **main:** release plugins-version-bump-changelog 1.0.0 ([#329](https://github.com/grafana/plugin-ci-workflows/issues/329)) ([31b57ff](https://github.com/grafana/plugin-ci-workflows/commit/31b57ff0db96742dadbf22cbffe3c7a1e185560f))
* **main:** release plugins-version-bump-changelog 1.1.0 ([#340](https://github.com/grafana/plugin-ci-workflows/issues/340)) ([d0d69c5](https://github.com/grafana/plugin-ci-workflows/commit/d0d69c5a1890ada83d93217b7e9eed9fce3dbdf9))

## [3.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v3.0.0...ci-cd-workflows/v3.1.0) (2025-10-03)


### 🎉 Features

* **ci:** add job to check for workflows references in pr-checks.yml ([#315](https://github.com/grafana/plugin-ci-workflows/issues/315)) ([2ae9272](https://github.com/grafana/plugin-ci-workflows/commit/2ae92720c26f0b4645970cf006ab065a1dda9d8a))
* **workflows:** fail ci for failed signs on ops and prod ([#300](https://github.com/grafana/plugin-ci-workflows/issues/300)) ([25aadee](https://github.com/grafana/plugin-ci-workflows/commit/25aadeeb2091eb2ea443a25d478ef296a5ac87c5))


### 🐛 Bug Fixes

* add argo input to decouple catalog+argo ([#311](https://github.com/grafana/plugin-ci-workflows/issues/311)) ([22dfd81](https://github.com/grafana/plugin-ci-workflows/commit/22dfd818077cdfe89d2155b4c70e5310da318638))


### 🔧 Chores

* **cd:** make CD workflow fail if Argo step fails ([#313](https://github.com/grafana/plugin-ci-workflows/issues/313)) ([df4b164](https://github.com/grafana/plugin-ci-workflows/commit/df4b164c37c7b2cdf8ca2b4811019126674466b6))
* **deps:** update actions/create-github-app-token action to v2.1.4 ([#312](https://github.com/grafana/plugin-ci-workflows/issues/312)) ([9e752b9](https://github.com/grafana/plugin-ci-workflows/commit/9e752b9bd01ba0b6fcf2755ba4833aad43ece962))
* **deps:** update step-security/harden-runner action to v2.13.1 ([#295](https://github.com/grafana/plugin-ci-workflows/issues/295)) ([670e07f](https://github.com/grafana/plugin-ci-workflows/commit/670e07f83392185c36009648b10e94037fc200c0))

## [3.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v2.0.0...ci-cd-workflows/v3.0.0) (2025-09-26)


### ⚠ BREAKING CHANGES

* **deps:** Bump Go version used to build plugin from Go 1.23 to Go 1.24, bump golangci-lint to v1.64.8 ([#292](https://github.com/grafana/plugin-ci-workflows/issues/292))
* **deps:** Bump default Node.js version used to build plugin from 20 to 22 (Active LTS) ([#291](https://github.com/grafana/plugin-ci-workflows/issues/291))

### 🐛 Bug Fixes

* add prod-canary ([#280](https://github.com/grafana/plugin-ci-workflows/issues/280)) ([df43691](https://github.com/grafana/plugin-ci-workflows/commit/df43691c48b0f5a0b3b9bcf6c94c63aa8939c9bf))
* bump e2e-versions to get plugin.json lookup fix  ([#307](https://github.com/grafana/plugin-ci-workflows/issues/307)) ([4fc11cc](https://github.com/grafana/plugin-ci-workflows/commit/4fc11cc331c32e47000444319c4cc70899bcc700))
* **worflows/ci:** make .nvmrc be used over the default node version ([#299](https://github.com/grafana/plugin-ci-workflows/issues/299)) ([2908cea](https://github.com/grafana/plugin-ci-workflows/commit/2908cea8876d7c26e63bdbd3458d28f9681712d1))


### 🤖 Continuous Integrations

* use conventional commits title for PR that restores rolling release ([#289](https://github.com/grafana/plugin-ci-workflows/issues/289)) ([1f78e66](https://github.com/grafana/plugin-ci-workflows/commit/1f78e66915b8f734504e24299b5eb94126a1949e))


### 🔧 Chores

* add zizmor config and ignore "unpinned-uses" for plugin-ci-workflows references ([#285](https://github.com/grafana/plugin-ci-workflows/issues/285)) ([1ad04f9](https://github.com/grafana/plugin-ci-workflows/commit/1ad04f98e1588586591a9f9b38289e1a6073666a))
* **deps:** Bump default Node.js version used to build plugin from 20 to 22 (Active LTS) ([#291](https://github.com/grafana/plugin-ci-workflows/issues/291)) ([080c28b](https://github.com/grafana/plugin-ci-workflows/commit/080c28b04265b4c7333b533e797e951dfb0c3b66))
* **deps:** Bump Go version used to build plugin from Go 1.23 to Go 1.24, bump golangci-lint to v1.64.8 ([#292](https://github.com/grafana/plugin-ci-workflows/issues/292)) ([124ff1c](https://github.com/grafana/plugin-ci-workflows/commit/124ff1cc9e488f2b2b630453a372f8fb0e2e6d79))
* **deps:** Bump Trufflehog to v3.90.6 ([9c039a5](https://github.com/grafana/plugin-ci-workflows/commit/9c039a5e04bb2bbd6f665bf199de0185728f1a6a))
* **deps:** update actions/checkout action to v5 ([#286](https://github.com/grafana/plugin-ci-workflows/issues/286)) ([74a9e53](https://github.com/grafana/plugin-ci-workflows/commit/74a9e531e203fe5abf6dcef4d509857a4c976247))
* manually bumping version of e2e-versions action ([#304](https://github.com/grafana/plugin-ci-workflows/issues/304)) ([2d617a5](https://github.com/grafana/plugin-ci-workflows/commit/2d617a5adc492cae4668d1455d7ac8f2592de0c7))
* pinning e2e-versions and wait-for-grafana ([#301](https://github.com/grafana/plugin-ci-workflows/issues/301)) ([017fa07](https://github.com/grafana/plugin-ci-workflows/commit/017fa07ea57b0bcdd0c0dc33bc3c5da6ae300d82))

## [2.0.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v1.2.0...ci-cd-workflows/v2.0.0) (2025-09-09)


### ⚠ BREAKING CHANGES

* Add support for tagged releases ([#282](https://github.com/grafana/plugin-ci-workflows/issues/282))
* **deps:** update actions/setup-go action to v6 ([#274](https://github.com/grafana/plugin-ci-workflows/issues/274))
* Add support for pinning plugin-ci-workflows to semver tags ([#216](https://github.com/grafana/plugin-ci-workflows/issues/216))

### 🎉 Features

* add step to cache playwright ([#253](https://github.com/grafana/plugin-ci-workflows/issues/253)) ([061c113](https://github.com/grafana/plugin-ci-workflows/commit/061c113e379efa0e0196eb9cad3e727ed0f2986d))
* add support for backend secrets ([#255](https://github.com/grafana/plugin-ci-workflows/issues/255)) ([1cb7ddc](https://github.com/grafana/plugin-ci-workflows/commit/1cb7ddcba0978c03806d5ae0a3c4eda7b1006f21))
* Add support for pinning plugin-ci-workflows to semver tags ([#216](https://github.com/grafana/plugin-ci-workflows/issues/216)) ([8458e50](https://github.com/grafana/plugin-ci-workflows/commit/8458e5069ef67cdd50c2afa94ddac1b99545c5d0))


### 📝 Documentation

* add example workflow for change scope plugins action ([#169](https://github.com/grafana/plugin-ci-workflows/issues/169)) ([eba74c1](https://github.com/grafana/plugin-ci-workflows/commit/eba74c1ae47e818595ed5fefbc5550ce758241d7))


### 🤖 Continuous Integrations

* Add support for tagged releases ([#282](https://github.com/grafana/plugin-ci-workflows/issues/282)) ([ccd1f75](https://github.com/grafana/plugin-ci-workflows/commit/ccd1f75486be7f7290a6467d1c2c4f0fc343f898))


### 🔧 Chores

* **deps:** update actions/attest-build-provenance action to v3 ([#268](https://github.com/grafana/plugin-ci-workflows/issues/268)) ([1a170e5](https://github.com/grafana/plugin-ci-workflows/commit/1a170e5d94d91adaf3a0c2f79267df02c4657851))
* **deps:** update actions/checkout action to v5 ([#230](https://github.com/grafana/plugin-ci-workflows/issues/230)) ([d4ad142](https://github.com/grafana/plugin-ci-workflows/commit/d4ad142587ec6383f1d03f6998b675d4f713e3d4))
* **deps:** update actions/github-script action to v8 ([#277](https://github.com/grafana/plugin-ci-workflows/issues/277)) ([9a182f0](https://github.com/grafana/plugin-ci-workflows/commit/9a182f0875c7245f28b68477be1b6ffa29c654f0))
* **deps:** update actions/setup-go action to v6 ([#274](https://github.com/grafana/plugin-ci-workflows/issues/274)) ([66cf8ba](https://github.com/grafana/plugin-ci-workflows/commit/66cf8bad1ea05b14659adc0d592e4732a16470d9))
* **deps:** update amannn/action-semantic-pull-request action to v6 ([#234](https://github.com/grafana/plugin-ci-workflows/issues/234)) ([4179d5a](https://github.com/grafana/plugin-ci-workflows/commit/4179d5a711f2a43297a318b0c64d68e2b88aa009))
* **deps:** update google-github-actions/auth action to v2.1.13 ([#260](https://github.com/grafana/plugin-ci-workflows/issues/260)) ([7d4bfda](https://github.com/grafana/plugin-ci-workflows/commit/7d4bfdafad4b0900c1b91cb4628b6ef8618fb30f))
* **deps:** update google-github-actions/auth action to v3 ([#269](https://github.com/grafana/plugin-ci-workflows/issues/269)) ([4415c03](https://github.com/grafana/plugin-ci-workflows/commit/4415c03ca3eec53db5b1e5470ddea31ba1e02b2e))
* **deps:** update google-github-actions/setup-gcloud action to v2.2.1 ([#250](https://github.com/grafana/plugin-ci-workflows/issues/250)) ([ebe7e7b](https://github.com/grafana/plugin-ci-workflows/commit/ebe7e7beb9c816edea862e524a182310d114c721))
* **deps:** update google-github-actions/setup-gcloud action to v3 ([#251](https://github.com/grafana/plugin-ci-workflows/issues/251)) ([429f118](https://github.com/grafana/plugin-ci-workflows/commit/429f118cccf4b92c9038c41c3d9420a492edc74b))
* **deps:** update google-github-actions/upload-cloud-storage action to v2.2.4 ([#271](https://github.com/grafana/plugin-ci-workflows/issues/271)) ([2103538](https://github.com/grafana/plugin-ci-workflows/commit/21035385f0b98e644cc5f3262c5206ccfbdedad3))
* **deps:** update google-github-actions/upload-cloud-storage action to v3 ([#272](https://github.com/grafana/plugin-ci-workflows/issues/272)) ([7634080](https://github.com/grafana/plugin-ci-workflows/commit/76340806b625213d3219c0ad4385ffb74c16e3b3))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v1.3.0 ([#243](https://github.com/grafana/plugin-ci-workflows/issues/243)) ([929a251](https://github.com/grafana/plugin-ci-workflows/commit/929a2518a32ea0d20c6c1e07fd65fa540c2e7882))
* **deps:** update grafana/shared-workflows/trigger-argo-workflow action to v1.2.0 ([#247](https://github.com/grafana/plugin-ci-workflows/issues/247)) ([d613f64](https://github.com/grafana/plugin-ci-workflows/commit/d613f64e77f3b7da62a0a16156235ff2b373cebd))
* **deps:** update softprops/action-gh-release action to v2.3.3 ([#281](https://github.com/grafana/plugin-ci-workflows/issues/281)) ([e010fd3](https://github.com/grafana/plugin-ci-workflows/commit/e010fd3d9696478e61601f7d744b21b4ede91f1a))

## [1.2.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v1.1.2...ci-cd-workflows/v1.2.0) (2025-08-21)


### 🎉 Features

* add option to disable docs publishing alltogether ([#237](https://github.com/grafana/plugin-ci-workflows/issues/237)) ([817b34f](https://github.com/grafana/plugin-ci-workflows/commit/817b34fe61d0f1be7bf6e76804d6e9b98108b0e3))
* add publish to catalog as pending option in ci and publish action ([#240](https://github.com/grafana/plugin-ci-workflows/issues/240)) ([0086720](https://github.com/grafana/plugin-ci-workflows/commit/00867201b23dd72abcc90b4746af139c90e0cebd))
* allow all workflows to set both node-version-file and node-version ([#208](https://github.com/grafana/plugin-ci-workflows/issues/208)) ([29a45db](https://github.com/grafana/plugin-ci-workflows/commit/29a45dbcdf7fded1f92f5c07495684595db2ac4d))
* allow passing of secrets to frontend build steps ([#222](https://github.com/grafana/plugin-ci-workflows/issues/222)) ([aebe053](https://github.com/grafana/plugin-ci-workflows/commit/aebe053353b0e1382be7538ab6e02236861358ac))
* **ci:** Add support for authenticating to NPM Google Artifact Registry ([#224](https://github.com/grafana/plugin-ci-workflows/issues/224)) ([87549ef](https://github.com/grafana/plugin-ci-workflows/commit/87549ef5afcb00132116658770a47b9229acdba1))
* **playwright:** env for GRAFANA_VERSION to allow the playwright config access ([#206](https://github.com/grafana/plugin-ci-workflows/issues/206)) ([ab20c6a](https://github.com/grafana/plugin-ci-workflows/commit/ab20c6a21e6da6722952759a57d1aa4057a2e118))
* **publish:** Sanity check ZIP files before publishing to catalog ([#199](https://github.com/grafana/plugin-ci-workflows/issues/199)) ([f799b45](https://github.com/grafana/plugin-ci-workflows/commit/f799b45c37748ac4c1426a79256d0c40c9c07648))
* Switch runners for exported workflows to self-hosted ones ([#217](https://github.com/grafana/plugin-ci-workflows/issues/217)) ([2851e10](https://github.com/grafana/plugin-ci-workflows/commit/2851e1098cbdac81eeaf8664d774be08bb84459a))


### 🐛 Bug Fixes

* **cd:** github draft optional, omit commits ([#202](https://github.com/grafana/plugin-ci-workflows/issues/202)) ([200078a](https://github.com/grafana/plugin-ci-workflows/commit/200078afee7387a1bb615a0961fb530297ac6451))
* **ci:** Fix NPM auth when running Playwright E2E tests ([#231](https://github.com/grafana/plugin-ci-workflows/issues/231)) ([8da89c2](https://github.com/grafana/plugin-ci-workflows/commit/8da89c22b1e96fe930b9b23be909d4e75bc341a9))
* Fix test-docs and publish-docs steps failing ([#225](https://github.com/grafana/plugin-ci-workflows/issues/225)) ([a17fdd6](https://github.com/grafana/plugin-ci-workflows/commit/a17fdd6e0e71870b665f94ca4132e06a64417aff))
* pass node-version down from ci to playwright ([#219](https://github.com/grafana/plugin-ci-workflows/issues/219)) ([840c01b](https://github.com/grafana/plugin-ci-workflows/commit/840c01bf99d7d9135c327e528abe1673072d90f5))


### 🤖 Continuous Integrations

* Switch runners for internal workflows to self-hosted ones ([#218](https://github.com/grafana/plugin-ci-workflows/issues/218)) ([d049b9d](https://github.com/grafana/plugin-ci-workflows/commit/d049b9d62f92cea820ff6b5a9c9a7b8db0bc908e))


### 🔧 Chores

* **deps:** update actions/checkout action to v4.3.0 ([#229](https://github.com/grafana/plugin-ci-workflows/issues/229)) ([7e02ef2](https://github.com/grafana/plugin-ci-workflows/commit/7e02ef237cad8a878b019502c854c0087f917c71))
* **deps:** update actions/create-github-app-token action to v2.1.0 ([#226](https://github.com/grafana/plugin-ci-workflows/issues/226)) ([486d5d6](https://github.com/grafana/plugin-ci-workflows/commit/486d5d665b8ca641b397fa2db72d4069f53d7b74))
* **deps:** update actions/create-github-app-token action to v2.1.1 ([#228](https://github.com/grafana/plugin-ci-workflows/issues/228)) ([d74d260](https://github.com/grafana/plugin-ci-workflows/commit/d74d260b1cac3551354981a6991e402fce04717f))
* **deps:** update actions/download-artifact action to v5 ([#210](https://github.com/grafana/plugin-ci-workflows/issues/210)) ([3581472](https://github.com/grafana/plugin-ci-workflows/commit/358147235f8c7770ce7ad64fdf878f0b12a8a181))
* **deps:** update google-github-actions/setup-gcloud action to v2.2.0 ([#227](https://github.com/grafana/plugin-ci-workflows/issues/227)) ([6fe0d0b](https://github.com/grafana/plugin-ci-workflows/commit/6fe0d0b17e6ec4cf9ea7d64b95f2e44fd057d561))
* **deps:** update googleapis/release-please-action action to v4.3.0 ([#244](https://github.com/grafana/plugin-ci-workflows/issues/244)) ([b148a5a](https://github.com/grafana/plugin-ci-workflows/commit/b148a5a472e0d821598970265c8f19dbc9706939))
* Fix some Zizmor issues ([#211](https://github.com/grafana/plugin-ci-workflows/issues/211)) ([5007dce](https://github.com/grafana/plugin-ci-workflows/commit/5007dce7256b91109fad412e29cd9bdca1078e9b))

## [1.1.2](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v1.1.1...ci-cd-workflows/v1.1.2) (2025-08-05)


### 🐛 Bug Fixes

* moving secret fetching up ([#163](https://github.com/grafana/plugin-ci-workflows/issues/163)) ([e478422](https://github.com/grafana/plugin-ci-workflows/commit/e478422847f9e1c0df5535b79f5182c58e68efca))
* **publish:** Fix cd-style push events not being considered trusted ([#198](https://github.com/grafana/plugin-ci-workflows/issues/198)) ([34e0b28](https://github.com/grafana/plugin-ci-workflows/commit/34e0b281238a74d4dd7eb8886ea1c331db616ee4))
* **publish:** Fix secrets not being passed to Playwright when publishing ([#196](https://github.com/grafana/plugin-ci-workflows/issues/196)) ([71132a3](https://github.com/grafana/plugin-ci-workflows/commit/71132a38602f14d6f3cf50c26bc34071679bdf3b))


### 📝 Documentation

* add more about scopes input ([#171](https://github.com/grafana/plugin-ci-workflows/issues/171)) ([0b5c370](https://github.com/grafana/plugin-ci-workflows/commit/0b5c37064531d725ec257153a27de03107352201))


### 🤖 Continuous Integrations

* Add workflow for ensuring examples/base/README.md is up-to-date ([#191](https://github.com/grafana/plugin-ci-workflows/issues/191)) ([1ce6526](https://github.com/grafana/plugin-ci-workflows/commit/1ce652685b2b04de2b516f4e438d6fcaaf8b1bc8))


### 🔧 Chores

* **deps:** Bump google-github-actions/upload-cloud-storage ([#189](https://github.com/grafana/plugin-ci-workflows/issues/189)) ([4a55c8d](https://github.com/grafana/plugin-ci-workflows/commit/4a55c8d55981e2ab965acedfabd2df260c74dea9))
* **deps:** update google-github-actions/auth action to v2.1.11 ([#176](https://github.com/grafana/plugin-ci-workflows/issues/176)) ([f0c05fe](https://github.com/grafana/plugin-ci-workflows/commit/f0c05fe0b70002c6831a98f1f1ac9770952d74aa))
* **deps:** update google-github-actions/auth action to v2.1.12 ([#201](https://github.com/grafana/plugin-ci-workflows/issues/201)) ([de83d72](https://github.com/grafana/plugin-ci-workflows/commit/de83d728fef7e0b569b36f179d54147f2b29c30c))
* **deps:** update google-github-actions/setup-gcloud action to v2.1.5 ([#177](https://github.com/grafana/plugin-ci-workflows/issues/177)) ([3aa265b](https://github.com/grafana/plugin-ci-workflows/commit/3aa265b3fb17ec192b912b8cd4f50f2510d6ece2))
* **deps:** update step-security/harden-runner action to v2.13.0 ([#179](https://github.com/grafana/plugin-ci-workflows/issues/179)) ([bb88fd6](https://github.com/grafana/plugin-ci-workflows/commit/bb88fd6043e0170b79f1cbb629d9cf48442384a6))

## [1.1.1](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v1.1.0...ci-cd-workflows/v1.1.1) (2025-07-11)


### 📝 Documentation

* Improvements to documentation and examples ([#159](https://github.com/grafana/plugin-ci-workflows/issues/159)) ([da3d700](https://github.com/grafana/plugin-ci-workflows/commit/da3d700ad152a55b04526cfefed731e858fcaa56))

## [1.1.0](https://github.com/grafana/plugin-ci-workflows/compare/ci-cd-workflows/v1.0.0...ci-cd-workflows/v1.1.0) (2025-07-08)


### 🎉 Features

* allow custom working directory for plugins ([#110](https://github.com/grafana/plugin-ci-workflows/issues/110)) ([0e6a972](https://github.com/grafana/plugin-ci-workflows/commit/0e6a972a3dde0c1a7a50deabaa3e4fa29f353aa1))
* **cd:** Pass Playwright inputs to the ci workflow ([#70](https://github.com/grafana/plugin-ci-workflows/issues/70)) ([9afb3f7](https://github.com/grafana/plugin-ci-workflows/commit/9afb3f7acb0b343a6012d25465628b116395afaf))
* dockerized playwright tests ([#67](https://github.com/grafana/plugin-ci-workflows/issues/67)) ([66de69f](https://github.com/grafana/plugin-ci-workflows/commit/66de69feb58f1396501be4a1459f5a93de35174b))
* **playwright:** allow custom plugin directories ([#119](https://github.com/grafana/plugin-ci-workflows/issues/119)) ([8bfca2e](https://github.com/grafana/plugin-ci-workflows/commit/8bfca2e92d8969217b8ddd68d99f5ab728496843))
* simplify playwright docker e2e with profiles ([#103](https://github.com/grafana/plugin-ci-workflows/issues/103)) ([fb156a0](https://github.com/grafana/plugin-ci-workflows/commit/fb156a03982a2a5c31ac7c74e873a25675ce6e34))


### 🐛 Bug Fixes

* CD action to avoid referring to non-existent input ([#106](https://github.com/grafana/plugin-ci-workflows/issues/106)) ([1114ffd](https://github.com/grafana/plugin-ci-workflows/commit/1114ffdf4bac5c3cf79b0db015852fd0842fccd9))
* remove accidental reference to nonexistent input in playwright step ([#111](https://github.com/grafana/plugin-ci-workflows/issues/111)) ([34e7433](https://github.com/grafana/plugin-ci-workflows/commit/34e743382725933117deb4f2e9219cb848220358))


### 💄 Styles

* add empty lines for tesing releases ([#157](https://github.com/grafana/plugin-ci-workflows/issues/157)) ([faed828](https://github.com/grafana/plugin-ci-workflows/commit/faed828ef944db9b8280f0b04edf5ec14b6c87a8))


### 🤖 Continuous Integrations

* Add final job to check for E2E tests matrix status ([#94](https://github.com/grafana/plugin-ci-workflows/issues/94)) ([d6962c2](https://github.com/grafana/plugin-ci-workflows/commit/d6962c2352b969a252355978092dbcfbfd90a643))
* Add Trufflehog secrets scanning for packaged plugin ZIP files ([#12](https://github.com/grafana/plugin-ci-workflows/issues/12)) ([97c03bc](https://github.com/grafana/plugin-ci-workflows/commit/97c03bcccd8dc75490b418c2a43ca4284dcf4a1e))
* Allow passing secrets to Playwright ([#141](https://github.com/grafana/plugin-ci-workflows/issues/141)) ([dfa6b3e](https://github.com/grafana/plugin-ci-workflows/commit/dfa6b3e6f5357a9c73a0f91bf8b70aeb5a6ebc53))
* Fix checkout for forks ([#96](https://github.com/grafana/plugin-ci-workflows/issues/96)) ([afa8eb2](https://github.com/grafana/plugin-ci-workflows/commit/afa8eb23b0520f0f5d08b78ef2104bbee535ff93))
* Fix docs exist check ([#29](https://github.com/grafana/plugin-ci-workflows/issues/29)) ([d3f2a6c](https://github.com/grafana/plugin-ci-workflows/commit/d3f2a6c8101f5d0d53ff242bd01217f64d309855))
* Fix error when packaging plugin for fork PRs ([#143](https://github.com/grafana/plugin-ci-workflows/issues/143)) ([63de1b3](https://github.com/grafana/plugin-ci-workflows/commit/63de1b32f52af50ed2a4921a29f72e1a769389fa))
* Fix GCS upload path when targeting non-main branches ([#25](https://github.com/grafana/plugin-ci-workflows/issues/25)) ([151411c](https://github.com/grafana/plugin-ci-workflows/commit/151411cb013932c696297fe206963e8575145e9d))
* Fix GCS upload skipped for push events ([#43](https://github.com/grafana/plugin-ci-workflows/issues/43)) ([fa5e7de](https://github.com/grafana/plugin-ci-workflows/commit/fa5e7ded40b90ff05dde3ea6410c9dbe1a1da33d))
* Fix IS_FORK for push events ([#44](https://github.com/grafana/plugin-ci-workflows/issues/44)) ([99e00b7](https://github.com/grafana/plugin-ci-workflows/commit/99e00b79cbedb46d4034119d1b7d91de38cb0fe1))
* Trufflehog: Only report verified and unknown secrets ([#22](https://github.com/grafana/plugin-ci-workflows/issues/22)) ([aa4c703](https://github.com/grafana/plugin-ci-workflows/commit/aa4c703a6a7d3eec99d36a5e77e2d586435d6ff6))


### 🔧 Chores

* Bump default Go version to 1.23 ([#27](https://github.com/grafana/plugin-ci-workflows/issues/27)) ([24c53b5](https://github.com/grafana/plugin-ci-workflows/commit/24c53b5bf16237ef0b863a6a7f18c46374728d7d))
* Bump softprops/action-gh-release to v2.2.1 ([#23](https://github.com/grafana/plugin-ci-workflows/issues/23)) ([9ca12b0](https://github.com/grafana/plugin-ci-workflows/commit/9ca12b0e1badfbe0c4ee8e4af6bcae6af5cdb552))
* **deps:** Bump actions/attest-build-provenance from 2.2.3 to 2.3.0 ([#79](https://github.com/grafana/plugin-ci-workflows/issues/79)) ([c1fed14](https://github.com/grafana/plugin-ci-workflows/commit/c1fed14d01f040f9ad828bc32366c1f5e99399f9))
* **deps:** Bump actions/attest-build-provenance from 2.3.0 to 2.4.0 ([#137](https://github.com/grafana/plugin-ci-workflows/issues/137)) ([acb4a6b](https://github.com/grafana/plugin-ci-workflows/commit/acb4a6b6d26e0e978386752a31a6340bfc01b445))
* **deps:** Bump actions/create-github-app-token from 1.12.0 to 2.0.2 ([#77](https://github.com/grafana/plugin-ci-workflows/issues/77)) ([9132940](https://github.com/grafana/plugin-ci-workflows/commit/91329403f85b22e31ac6cbe83910352b593fd090))
* **deps:** Bump actions/create-github-app-token from 2.0.2 to 2.0.6 ([#108](https://github.com/grafana/plugin-ci-workflows/issues/108)) ([81fe284](https://github.com/grafana/plugin-ci-workflows/commit/81fe284f10a1b56fba6e44027ca531e17b66ea71))
* **deps:** Bump actions/download-artifact from 4.2.1 to 4.3.0 ([#76](https://github.com/grafana/plugin-ci-workflows/issues/76)) ([1d59387](https://github.com/grafana/plugin-ci-workflows/commit/1d59387e7c96310085602f880d99f37c6d4f7649))
* **deps:** Bump actions/setup-node from 4.3.0 to 4.4.0 ([#81](https://github.com/grafana/plugin-ci-workflows/issues/81)) ([e94caab](https://github.com/grafana/plugin-ci-workflows/commit/e94caab2af542079166419080a112aebd40e25e5))
* **deps:** Bump google-github-actions/auth from 2.1.8 to 2.1.10 ([#78](https://github.com/grafana/plugin-ci-workflows/issues/78)) ([78b05bb](https://github.com/grafana/plugin-ci-workflows/commit/78b05bb72822848b39f72f91f47f12d9057666f2))
* **deps:** Bump softprops/action-gh-release from 2.2.1 to 2.2.2 ([#80](https://github.com/grafana/plugin-ci-workflows/issues/80)) ([6156f9c](https://github.com/grafana/plugin-ci-workflows/commit/6156f9c7efac2d99f180260dcbff8c6221aaa7e2))
* **deps:** Bump softprops/action-gh-release from 2.2.2 to 2.3.2 ([#136](https://github.com/grafana/plugin-ci-workflows/issues/136)) ([669131a](https://github.com/grafana/plugin-ci-workflows/commit/669131a0b4fb6c35fe8e20f16d149c375dbde80a))
* Fix actionlint warnings ([#83](https://github.com/grafana/plugin-ci-workflows/issues/83)) ([9bacf72](https://github.com/grafana/plugin-ci-workflows/commit/9bacf72016cc3cd1b0fdd0eacf10baccdaf4f87c))
* Setup release please for actions versioning ([#151](https://github.com/grafana/plugin-ci-workflows/issues/151)) ([5962b96](https://github.com/grafana/plugin-ci-workflows/commit/5962b96ab9016ee5e893c0ef9ef51977388c04ee))
* some nitpicks ([#8](https://github.com/grafana/plugin-ci-workflows/issues/8)) ([4cf907a](https://github.com/grafana/plugin-ci-workflows/commit/4cf907a5633af8a47eb4e549135b18b1604a001e))
* Use get-vault-secrets without exporting env variables ([#130](https://github.com/grafana/plugin-ci-workflows/issues/130)) ([0ff10ef](https://github.com/grafana/plugin-ci-workflows/commit/0ff10ef11ee73912d45684a3820acdce88dd20ee))

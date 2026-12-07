# task-170 gostd corpus — staging sha256 manifest

Master manifest for ALL landed gostd files on layola13/gosa main
(unified per Muse relay 21107, 2026-11-28 23:11 CST): the 37 corpus files
landed in commit 7c20ea63 (parent 10b1d29), the wave-2 packages landed in
commit ab47e7d6 (archive/tar, archive/zip, compress/bzip2 + manifests),
compress/flate landed in commit eb789b79, compress/gzip landed in
commit 090d08c8, compress/lzw landed in commit 5f338e07, compress/zlib landed in
commit 01da638c, container/heap landed in commit f09db1d6,
container/list landed in commit 6ab07366, container/ring landed in
commit 2c218ed2, crypto landed in commit b6b27991, crypto/aes landed in
commit e42bb08d, and crypto/cipher landing with this batch. Per-package MANIFEST-*.md files remain as sub-manifests;
this file governs. Entries are the sha256 of the files as they stood in
xiaohuoche pre-push staging
(`~/workspace/task170-work/corpus-landing-170/staging/gostd/` for the
original 37; `~/workspace/task170-work/wave2/` for wave-2 + flate +
gzip) — the baseline for the (liv)/(lv) landing re-verification (Muse
relay 18976, 2026-11-28 10:16 CST).

Verified 2026-11-28 ~10:17 CST: `sha256sum -c` against staging, 37/37 OK.
CENSUS-170.md does NOT contain per-file sha, so this file is the baseline.

Updated 2026-11-28 ~12:47 CST per Muse ruling 19457 (landing of the livlv ① fixes): errors.sla, math.sla, strconv.sla now list the fixed shas (c87396cf… / 537ff6a7… / a2caa934…); the other 34 lines unchanged. Pushed to gosa main in the same commit as the three fixed files.

ed271317af6029c3fc9e941c78e5d63241698eada388b9121e36b9f0d82a7af5  gostd/MANIFEST-archive_tar.md
7e744650c58d115168c8c1f824d2b01cf8eba22ee9c9922634615d859774e101  gostd/MANIFEST-archive_zip.md
69e49f2d9bcba11c4eb2533ba2fa284905d34161c285a70ea406a21b3526300c  gostd/MANIFEST-compress_bzip2.md
5e525feeadbbbd13d24228b7453a95322f5615c8e4774cb0e7886636f8730d98  gostd/MANIFEST-compress_flate.md
82fe63bcb6f77a9226822f40f158ffdca66a3cc6eb626351258d269fc4d32246  gostd/MANIFEST-compress_gzip.md
b575434da5e93fdb4cfafc641900b5d2589462cb2308c222a68651a448427b92  gostd/MANIFEST-compress_lzw.md
0f767e6370ea7577f3e234d2001a6a521c2b8c050ec648e19a8685ea14664443  gostd/MANIFEST-compress_zlib.md
631db12357fe532c3ed9481cf3e05cd54f49c396016a3298d606690e06150c21  gostd/MANIFEST-container_heap.md
65a985866c2c31ca7f4b06e7ca685ab35c22c9665d6d471365abac5cbd4af7e9  gostd/MANIFEST-container_list.md
5fa2417b77ced454d00136ad3279d0ac02e040df1d2d3856ecf09a1b1dc36c0c  gostd/MANIFEST-container_ring.md
05cf109e5fbe05b143a351b8b24270a073220dd6836f0871552c34834cdac058  gostd/archive_tar.sla
a5556b0736d9f88865fbf2ff0c9acda6fee536089b7693f09d18a003a3782067  gostd/archive_zip.sla
f1848b7eaf46e273304b24a2828390b799872c43950a8edcdb3c4c210dc47222  gostd/base64.sla
1daefc65e38502ae45d687529c9847636ae2fa4496ae1705506fad78f2c23bcb  gostd/bufio.sla
dfe90ec5695c3353995c85ea89e478a02aac74dc6f12e1c753a4c9e14df6e05f  gostd/bytes.sla
e38f6401bf07592996c2421c1dcf4d7b1334249e07958da843eaf9023d7a29b8  gostd/cmp.sla
4008534670a2811000a59e6d184b1e4fe2eb6214ce202931dd04b6f960e2ac29  gostd/compress_bzip2.sla
e4700241942305d18ac18770125fa7bf90f752d96291ef85889d402b5bbed529  gostd/compress_flate.sla
87057bbeb355e07265bdfa9cccced510f55acd38ecc3e2d783fa3a91fa6d866a  gostd/compress_gzip.sla
2873ebb60fdbd6fa9a69281817d52d57e00ab8e97497d66f1210089745e5f8ff  gostd/compress_lzw.sla
1569d72e03c52ba1ff4d9338dfb364e23df560472e6213ef64800441a76c2683  gostd/compress_zlib.sla
9c91a33420e064ee4338b06c4e415b6789cad51afc3a90481438bd8deca1e680  gostd/container_heap.sla
bb3f7588f45d77c02370b8c222e93cab95f230420e8ca291922db869ce076a9f  gostd/container_list.sla
aa4ccf8ac5e084dd7c149be2a9aa2ef66e89f194a996096716beae9701c11674  gostd/container_ring.sla
788a68eefe137af77032716cb304a213cd6ce77b9bf0547cfbd57c2a3856c437  gostd/context.sla
ca86bb699f1e248717362db52386466e76efbbffc8e1da9f458efe155d301d00  gostd/crc32.sla
eb4454dfe7dde06fc62c96b05ac12c511849f5ad5038585e9daa7c165817915f  gostd/crypto.sla
d730d8fe69decc4cce863eca3a07f555f502b2d104a635ef2748ef830501bb8d  gostd/crypto_aes.sla
93f66c8db8580024e8850b804a0cbff615a835228bb02d6a953301adcdb8acfd  gostd/crypto_cipher.sla
e303815053495b2a05c0b776de303f111013ed92087a4488fe96e321d216a785  gostd/crypto_des.sla
ba096820b7d8652dc4684d9a8a9fff0b2997a23fa130ff516c4b4d8803b3227c  gostd/crypto_dsa.sla
af484cc9a4c2c78c6f76704cac043ac8538bef23ebeab8ddf28f77493e4f892a  gostd/crypto_ecdh.sla
62f2431f8c5022b0f4893589436184d2b1be5441810751276b70675689f2d19e  gostd/crypto_ecdsa.sla
b4d2956c9114b896ea3d64ca17c12c69d3f0774debe2b83676d8be0002b2532a  gostd/crypto_ed25519.sla
4e0039de2d56201f8872521346ddefa07f47685f732fa4be4ce1f6eab52db6ed  gostd/crypto_elliptic.sla
3c0b0a981be3b33e8f952a1d9f3b39914aef3670067c116d0158e247f7408b87  gostd/crypto_hkdf.sla
cd1c0bb2dfe0006155274efd624877152f4201e24af3e5bd18d2ec7ac6ea454f  gostd/crypto_hmac.sla
9db357a2ee46fdf88b341d44f6cd7d3547d8e137ce7426c2801985f98b70823c  gostd/crypto_hpke.sla
2f179abedc9fafa1a165560c5c2937790dc966c1c6531de94b61b96f1724d7e5  gostd/crypto_md5.sla
ac4417d1a5ff41508b21953ee45d01a58587801de6c5f80bf3d822c69354a326  gostd/crypto_mldsa.sla
5b63d5409185601a72e6c050cc149dbd1f5451d3f9b5eb2f3f64fd30f6c1e18a  gostd/MANIFEST-crypto_mldsa.md
1d963aabbf65d64feb0b3acd454544b1ef14d756850bf0032dfb4094bcee1fe4  gostd/crypto_mlkem.sla
ad4d809704f19c92539ac5b5a95294aabca48ec135c5c7742d07a2cbf4df6b46  gostd/MANIFEST-crypto_mlkem.md
61911c1220735ff1894a9f8a67414907757c661c168aa866f97bec9681b1cbef  gostd/crypto_pbkdf2.sla
b8a62901576b5033ddc9f690e341c063404e4b061e96c48b08fa1814396b1016  gostd/MANIFEST-crypto_pbkdf2.md
e9afa29587d92ec38ff84e6d71eabd8790a365f04c9c3fe650d68005d62e2ab5  gostd/crypto_rc4.sla
54905872bf4a8b2e647fbb198503dc5668afb16ba107a23ed339e4f6738b7a77  gostd/MANIFEST-crypto_rc4.md
1639719a41ff9d1e1153b43555b5f21af70ff54fe19abb86cbb4b954beea6683  gostd/crypto_rsa.sla
0a075466b87a3757789bd59b9b3f05d9badd95bdba6863e27eebcdca5170ce35  gostd/MANIFEST-crypto_rsa.md
2130d6a893953f61814377f58fff0b68ec82c0032869f70e8b52237ba23352a9  gostd/crypto_sha1.sla
f3fad538eae1b47015b6cd7bd0d27998e0d2afc2ce85f80195f35d67bba52c90  gostd/MANIFEST-crypto_sha1.md
fafc57d37bed777241b0f9c2c5295ed89ea9a16eabf459700da7347a48104166  gostd/crypto_sha256.sla
1f4d59b4bfe269b35fdd2a9f4a7c58f39238c75d6ecbe70f6f0fed8a37b49990  gostd/MANIFEST-crypto_sha256.md
0200d9222fa7d6e3feaed788e20b694052547f8bbb4f18f6a06c295fbebbd247  gostd/crypto_sha3.sla
9e75e5d152bd3ca3ade04bbb959f48ad70dda1d41a0721622d9e45f2ea8eaae7  gostd/MANIFEST-crypto_sha3.md
75e4dc07ff4839e5001ccda6d008edbeee7acbb3c47002e5e11b4c7329202a2a  gostd/crypto_sha512.sla
bca196f32aa7fc7014554831047a4ec564ed0acadaeda0b7678cab43777f2041  gostd/MANIFEST-crypto_sha512.md
49dae5dad69efe379ae90466dffcd0dd0e0502942e331b8259651abccd0e6f0a  gostd/crypto_subtle.sla
341a63d1ac1d43d665ef5470087af670f50d2bb9566f4de8d6a85bf3b227407d  gostd/MANIFEST-crypto_subtle.md
8d851c9e1e5ac34d36da0ccb036907db8b3617e3c855a271ad80be2524e798d5  gostd/debug_dwarf.sla
cc9acf3b443b0a4c1e7fa4708eda5847b0639539ca16c0aeff39159f3395921a  gostd/MANIFEST-debug_dwarf.md
95b2afdf2761769673ba5422c576c05b656c68a5ae052579f0a4938d0160c525  gostd/debug_elf.sla
2258657b4610ff5a23a9b31cd97dc57ae487649ade81f35264304f1907cd3564  gostd/MANIFEST-debug_elf.md
9e0fa09d976a79d2f42d2d56df3ae92319f8563e420f37abd6cf09940f37e940  gostd/debug_gosym.sla
5a0b09c14d2a979bc144b97ea0f27b4696dfab220229ef4caecc7d9b9c974691  gostd/MANIFEST-debug_gosym.md
e1274c0f788f19f022bc317589e0d4555cf5926a226e648150f87c149122f4b2  gostd/debug_macho.sla
956bdc49f65abef23f03b5616d0bfb25e409e5d87403730a777b40c5b75458aa  gostd/MANIFEST-debug_macho.md
73f3239f8af959956b7368a27fa31a8734ab17b15e12c8afc0195abbb8d900d7  gostd/debug_pe.sla
c9465223298c95618a8962049169931fa9f4f89bac61ad9a8fb04855c52b593c  gostd/MANIFEST-debug_pe.md
b91cd8503cb0d45d2ed2d87d6b1834223978826b4c4ccf6e605d8cc88916144f  gostd/debug_plan9obj.sla
0652c8cf5689f99203778f40a261697ba06628d105ee246420ab9f3a610fdf4a  gostd/MANIFEST-debug_plan9obj.md
150e175440a4236ec9dd7ea8a78e282b716c637aeb69ef1835a8132ffc5c273c  gostd/encoding.sla
5046da7196b51740bb4b4307324b78e4629f953bb4067e81b8de9054016b3323  gostd/MANIFEST-encoding.md
ef234bea23e699c128e9c2c59629ed8ca1828f544a05c9e01b46ad54e04b2334  gostd/path_filepath.sla
d7b3a767ba7a7c249e2129d1f8f9f1f6f451d3785fa592929d92f533a90777c0  gostd/MANIFEST-path_filepath.md
2ae0f7151502069bce912b0e7bfde105fd5fde2afc56b060b9924011c923d2f5  gostd/io_fs.sla
3cb3b84ea9375b0171f288c4aa6e2f09b2c84b77d24e9f6d34da234b821b4646  gostd/MANIFEST-io_fs.md
4b3f91f6e226f4091164742e0fe61b62c6784f5405fd2dbcd9677a99ab8fcce8  gostd/encoding_binary.sla
05294d0589a2e9a1e6d5467fba2141c8cd20cc22c5b7354bdcca28b72527e950  gostd/MANIFEST-encoding_binary.md
47f1b1bd34cea1b7ad93f0d6909106a2dca5993b61c9feab1ded701ab691bc63  gostd/unicode_utf16.sla
0dcf1b7f4ffbce9fdc661c75b5212f6aefcd4a7f86aba821b42d05dd6e41636b  gostd/MANIFEST-unicode_utf16.md
0a4b1837dcaa27201665f887a4f1a667ab2f5d94982f16da225b4ba6247221b6  gostd/math_big.sla
f2660fd9537d9b6f769b3a1415bea1f02a5bd806a509e6e922e9aafa85728049  gostd/MANIFEST-math_big.md
38db99bba652d518a16f05f27b6063de81792590c5ef0a8c9347563037f30f9f  gostd/math_bits.gsa
fb0949304f197f7d1c6bfbbad0cef5359901989c47e537b21cea542bc388bf87  gostd/MANIFEST-math_bits.md
96b155f98f77c674292f685222263b375dd4ce09aa07e29d2976dd0ec23c89c4  gostd/math_rand_v2.gsa
a08d7fc145f598a383ab5268543f326fc27cccbff57fa7867712312625715afe  gostd/MANIFEST-math_rand_v2.md
29d5632161ce665f27794a40f62f54dd08da8390ab9299f706b5e5173555a38b  gostd/net_url.gsa
2c79cf53218ee73493d9df2e38e8159598396802c87c12d310bf327c235243bb  gostd/MANIFEST-net_url.md
5bb78de8e233be82330270555f78c473b2d7f23b2ab989bae0140f6b8fecc0c2  gostd/unicode.gsa
570bd55f5dcb131cd924ed8a6e79f7014bd84d2e736e7e63682da5028aa95e73  gostd/MANIFEST-unicode.md
0b283afd95edb84a2e1775eecb21a3fe80af7bc9ecfd0850d9cb571d5d98ab3a  gostd/encoding_ascii85.gsa
d364ebf4b1ccc1ad597054b05edf50d7e4901987046373e46b6ea37a9296ce24  gostd/MANIFEST-encoding_ascii85.md
9cb6342166331fa433497bf0bca781a9f5b160a75d65edcb168ee06b9dc9feb7  gostd/encoding_asn1.gsa
6b09fac286bfe61ae0c79981c810b040ab071ee90ad8b21105dae4809af1f921  gostd/MANIFEST-encoding_asn1.md
c6688c21972ad8dcbdbaa72a591eabab6bbed74f73f1747e120327e0763e3b04  gostd/encoding_base32.gsa
a7c7947eb296a2c0667792a5b6653af5207eefcf7f881e2299704fe1ebd97e5e  gostd/MANIFEST-encoding_base32.md
182a857622f40341cd0537bd00392f7cb67d7163c229825366448c8d0fa9b22e  gostd/encoding_csv.gsa
4721e75e2369f9e46d722a2a9a147b05a8d2d91610522dee51d3de1d4f8bf91a  gostd/MANIFEST-encoding_csv.md
1f721e7a3dbcbcecb806929dcdc028cee9dd5b8caa8759db72723999809ed2c8  gostd/encoding_json.gsa
4616690ab58de4053dfc51b93265e31be7c1035ce845d5bca48289e916c72c8a  gostd/MANIFEST-crypto_md5.md
258faeaed576543a3a611a28d20b316639e55071bb55711472c9b39209a02890  gostd/MANIFEST-crypto_hpke.md
04fa46117546374f8d72d0775ed020980082873badc66a656f3b0c21a619c8a8  gostd/MANIFEST-crypto_hmac.md
26a8e063d8dea9a5658a9679ce8deb4cb51cd50093cb305d7892d826bebedc1e  gostd/MANIFEST-crypto_hkdf.md
6ad5b2c7af4a2ad71f95d5b914e36cc9ca4e7711e79515cbe1be06fe438c1a2c  gostd/MANIFEST-crypto_elliptic.md
f57fa29d79824080c6f3270afaeac37f81c2e8a14c03d31fca061ad91813259d  gostd/MANIFEST-crypto_ed25519.md
f0698882ec655d9dff2dfcaac6174a1a30698699d50c5ab864695db24c3f8be3  gostd/MANIFEST-crypto_ecdsa.md
e8170809e74f00e90f5564939fff2e8a5809b6ad0912e2d5a5b8d7f7da3ced02  gostd/MANIFEST-crypto_ecdh.md
10824d16c283fa112453a4b28db490aedba46080171149e956657bf6fec5dd44  gostd/MANIFEST-crypto_dsa.md
e23295b58632208eda7f745740688fe7ffb013e1e80268a1d979fd1edcc03b9c  gostd/MANIFEST-crypto_des.md
f0d516100ef81abfe43e39f1682f64fea1fef6e4d5be4a64ce86a1411f500f39  gostd/MANIFEST-crypto_cipher.md
50fd76cfc65a6142c5c6559d5b0d2919e149c374e0e93ac483d9933d95355621  gostd/MANIFEST-crypto_aes.md
724d0c7f30b4441c7631bc8563d834c0f43f637a5e3d9a8169e999b37f5995ed  gostd/MANIFEST-crypto.md
a7081ecdfd684cb6798462ba35639cd2cd312a9468a909e5b92f6bb31d382937  gostd/encoding_json.sla
8db879a48c7e72712bf4e8e6830ceb685a9da57d47b51f81a66a2d9b331aab8f  gostd/errors.sla
8949d15af6141f9fbee6c40b275f9e30bd46790554e1d5b98ee374aaf69aa8e0  gostd/flag.sla
64637d9cb97538bf4c142fca4290a95d38f3d8c72178922a720147779b8aa356  gostd/fmt.sla
cdf109ed54bf94971831cb7afd85e60244af3ba68121059c66b0046c298d479b  gostd/fnv.sla
1786bb2aa6c500da1eb7ff839aa6377aa2285a25f6bf94c7d70ffff316fafc23  gostd/hash.sla
770fc1bf0ea3d0d4f52926bb5bbf4f95fc3c5b710be5c25c0d8ea3d212eaeee6  gostd/hex.sla
517391ca1cdd2aa114ee5740d7aed60a84f9d5418220a0850e6a00bee84a94aa  gostd/io.sla
6bbf4c505ca124c4b44069befe23a25f473683f0f46bb991a49d537990ef7b12  gostd/log.sla
afa892be0abe81d87abf3ccedc5e93312b80e98fb8e8a044c36359358ec37f3c  gostd/maps.sla
b3dd5d5df672e78da0ffbb4b89d3064229a304794e4deda8e4d58575e9d59c3c  gostd/math.sla
a7febd5b6c2429b185065601d5ef4d26508a8206b911936e4cec60f7803a3e3a  gostd/path.sla
019d7190ee7427b29217dc193944acc066c4981eaa3ef9118b14c0ac6020323e  gostd/regexp.sla
82e7463f500d08380527e2b70b3d1bb419f3113f95e32a3182b6991ed456aa97  gostd/runtime.sla
b9e989dfdec7618e1154a6ff234c50e61a9e2e63f71f972f0dd0e9bba60b35e9  gostd/slices.sla
cc292904c2705743455fffdb697b5a4fe79336181720c17c28fdfa0e872bfe78  gostd/sort.sla
319b6fe1428a11dc795f691ddbdd4ec46ba7c4dfe14d305fae952a36b3296fa5  gostd/strconv.sla
8515f69b88f2bd03dec7bed41bdacf4f54d8dcdedf3629e4f6d2c5903ea874e7  gostd/strings.sla
c5ea34568236dcf566621086a40ce74242c6d0290bb94094b78cb0bdb857fb58  gostd/sync.sla
c5c165da086df557f285035388ed39f11ea83626be630e83df2a0fb2d70bfc14  gostd/sync_atomic.sla
24f62e5e802cc39668cceb7f26033f8c10b5e44852017bd8f4744a27ec86bb12  gostd/time.sla
866db60140b50097f3d9b5e2a3915839c79ca2fcf1f247dc8e0ad1873fd112f1  gostd/utf8.sla
3a73f8c0c042a930a6d25f00b2a21b90bf60abd32bd2b8f8a76cfc3e2fe6932d  gostd/MANIFEST-bufio.md
2eeab8f37d60cd4fa86f0d0457e19a73de0b27ef37f0fc5293abdf67e17199f2  gostd/MANIFEST-cmp.md
96bcc136114c6b0fa34996e48de200374186e9dd9bba057b73e526c118146f03  gostd/MANIFEST-context.md
09be6256bdffd27836b4835b5eec6800d9f8cb2aa4be12ae20388e9e5cc8ecd9  gostd/MANIFEST-encoding_json.md
6a9279b22fa347b279b771ee55bc01123bcb6d03417d7b4a5157d3ab66d29e2c  gostd/encoding_json_jsontext.gsa
cf7980746275d5db6938541abc955d5deb973114ae575750603a1e0da0a837b6  gostd/MANIFEST-encoding_json_jsontext.md
1aaf8b2e1015a5efadb1eaf657b27089877c9ba3e56c269fb64c05682258438f  gostd/net_netip.gsa
05c6f2305faa00576b47938577d97ce70582ce97ba6827a8b9a47fa645ca2b4b  gostd/MANIFEST-net_netip.md
e8419e0e31848924863db32696a2d4ddb85f6cbbb442958c3887fc10b07a4fb5  gostd/math_rand.gsa
cebe1dfcdfe12f12fa64e696692e5e522552998c1bc19e6fd7c32c4e2e3d9133  gostd/MANIFEST-math_rand.md
b7669d03f1f7d417982d14c0149d39d247f50f483b4fb0f539e355ef1c83e70f  gostd/text_tabwriter.gsa
624c2d2f6bc852b9a7c9f8afd57cffccb3f164d50d85f51c421ba72ffe0eed35  gostd/MANIFEST-text_tabwriter.md
051ff0902b6bb2bd28eee3fe6ba7ed6a8361c5f41c07cc3ce6e7ff80bcf4b4ba  gostd/testing_iotest.gsa
f7dca01e79038263096f1b3d55599542cd15b67d40cf93561848aeaf4cc4d865  gostd/MANIFEST-testing_iotest.md
eeadc876362a092c9ce3535b91560a0d1c6817812b78863524854d50e89cbd3c  gostd/regexp_syntax.gsa
f281a792cd2b2a3577f46cf59431f1fa173f1b60fda18ef5edb089fa9c791de9  gostd/MANIFEST-regexp_syntax.md
02ed3b50622a6cdb4804729eabe87dbff841e48836abd05e178fcd8c3b09c633  gostd/MANIFEST-log.md
06f737957440c0c6d4a0a3681dd73ddfc9681682826ac69567e635a6aedf0d54  gostd/MANIFEST-maps.md
c31a5d76fb506295b5a507a7451812c57977fbcf38c83dc36279341cb0fede08  gostd/MANIFEST-regexp.md
2a3b485ec26877e40d2cbbaa91ae881820de396cde3b779f2fca33bc762d86e8  gostd/MANIFEST-slices.md
e6946244a2388e2e7501a443867f52cf4f3dc84ccff63b5c01ae900f517a2157  gostd/MANIFEST-sync_atomic.md

Updated 2026-11-28 ~16:05 CST per Muse ruling R1538 (relay 20081, B1 route (a) corpus-side import): runtime.sla, sync.sla now list the post-import shas (82e7463f… / c5ea3456…); the other 35 lines unchanged. Pushed to gosa main in the same commit as the two edited files.

Updated 2026-11-29 ~00:17 CST per Muse relay 21107 (master-manifest unification): added the 6 wave-2 files landed in ab47e7d6 (archive/tar, archive/zip, compress/bzip2 + manifests) and the 2 compress/flate files landing with this batch; the other 37 lines unchanged. Total 45 files. Pushed to gosa main in the same commit as the flate files.

Updated 2026-11-29 ~01:1x CST per Muse relay 21359 (gzip batch release): added the 2 compress/gzip files landing with this batch; the other 45 lines unchanged. Total 47 files. Pushed to gosa main in the same commit as the gzip files.
Updated 2026-11-29 ~01:4x CST per Muse relay 21435 (lzw batch release): added the 2 compress/lzw files landing with this batch; the other 47 lines unchanged. Total 49 files. Pushed to gosa main in the same commit as the lzw files.

Updated 2026-11-29 ~02:0x CST per Muse relay 21480 (zlib batch release): added the 2 compress/zlib files landing with this batch; the other 49 lines unchanged. Total 51 files. Pushed to gosa main in the same commit as the zlib files.

Updated 2026-11-29 ~02:2x CST per Muse relay 21528 (heap batch release): added the 2 container/heap files landing with this batch; the other 51 lines unchanged. Total 53 files. Pushed to gosa main in the same commit as the heap files.

Updated 2026-11-29 ~03:0x CST per Muse relay 21609 (list batch release): added the 2 container/list files landing with this batch; the other 53 lines unchanged. Total 55 files. Pushed to gosa main in the same commit as the list files.

Updated 2026-11-29 ~03:1x CST per Muse relay 21647 (ring batch release; 21651: push executed by xiaohuoche himself per standing convention, main session does not push on his behalf): added the 2 container/ring files landing with this batch; the other 55 lines unchanged. Total 57 files. Pushed to gosa main in the same commit as the ring files.
Updated 2026-11-29 ~03:3x CST per Muse relay 21692 (crypto batch: DONE report + unified manifest on disk, release on Muse's three-condition check — old head 2c218ed2): added the 2 crypto files landing with this batch; the other 57 lines unchanged. Total 59 files. Pushed to gosa main in the same commit as the crypto files.
Updated 2026-11-29 ~03:5x CST per Muse relay 21710/21712 (crypto batch release, same terms as ring): added the 2 crypto/aes files landing with this batch; the other 59 lines unchanged. Total 61 files. Pushed to gosa main in the same commit as the crypto/aes files.
Updated 2026-11-29 ~04:5x CST per Muse relay 21748 (aes batch release, same terms as crypto): added the 2 crypto/cipher files landing with this batch; the other 61 lines unchanged. Total 63 files. Pushed to gosa main in the same commit as the crypto/cipher files.
Updated 2026-11-29 ~05:3x CST per Muse relay 21891 (cipher batch release, same terms as crypto/aes): added the 2 crypto/des files landing with this batch; the other 63 lines unchanged. Total 65 files. Pushed to gosa main in the same commit as the crypto/des files.
Updated 2026-11-29 ~06:3x CST per Muse relay 21961 (crypto/dsa batch, same terms as crypto/cipher): added the 2 crypto/dsa files landing with this batch; the other 65 lines unchanged. Total 67 files. Pushed to gosa main in the same commit as the crypto/dsa files.
Updated 2026-11-29 ~07:0x CST per Muse relay 22114 (crypto/ecdh batch, same terms as crypto/dsa): added the 2 crypto/ecdh files landing with this batch; the other 67 lines unchanged. Total 69 files. Pushed to gosa main in the same commit as the crypto/ecdh files.
Updated 2026-11-29 ~08:0x CST per Muse relay 22153 (crypto/ecdsa batch, same terms as crypto/ecdh): added the 2 crypto/ecdsa files landing with this batch; the other 69 lines unchanged. Total 71 files. Pushed to gosa main in the same commit as the crypto/ecdsa files.
Updated 2026-11-29 ~09:1x CST per Muse relay 22271 (crypto/ed25519 batch, same terms as crypto/ecdsa): added the 2 crypto/ed25519 files landing with this batch; the other 71 lines unchanged. Total 73 files. Pushed to gosa main in the same commit as the crypto/ed25519 files.
Updated 2026-11-29 ~10:0x CST per Muse relay 22384 (crypto/elliptic batch, same terms as crypto/ed25519): added the 2 crypto/elliptic files landing with this batch; the other 73 lines unchanged. Total 75 files. Pushed to gosa main in the same commit as the crypto/elliptic files.
Updated 2026-11-29 ~10:49 CST per Muse relay 22501 (crypto/hkdf batch, same terms as crypto/elliptic): added the 2 crypto/hkdf files landing with this batch; the other 75 lines unchanged. Total 77 files. Pushed to gosa main in the same commit as the crypto/hkdf files.
Updated 2026-11-29 ~11:06 CST per Muse relay 22590 (crypto/hmac batch, same terms as crypto/hkdf): added the 2 crypto/hmac files landing with this batch; the other 77 lines unchanged. Total 79 files. Pushed to gosa main in the same commit as the crypto/hmac files.
Updated 2026-11-29 ~13:53 CST per Muse relay 22816 (crypto/hpke batch, same terms as crypto/hmac): added the 2 crypto/hpke files landing with this batch; the other 79 lines unchanged. Total 81 files. Pushed to gosa main in the same commit as the crypto/hpke files.
Updated 2026-11-29 ~14:0x CST per Muse relay 22816 (crypto/md5 batch, same terms as crypto/hpke): added the 2 crypto/md5 files landing with this batch; the other 81 lines unchanged. Total 83 files. Pushed to gosa main in the same commit as the crypto/md5 files.
Updated 2026-11-29 ~14:13 CST per Muse relay 22835 (crypto/mldsa batch, same terms as crypto/hpke): added the 2 crypto/mldsa files landing with this batch; the other 83 lines unchanged. Total 85 files. Pushed to gosa main in the same commit as the crypto/mldsa files.
Updated 2026-11-29 ~20:19 CST per Muse relay 23053 (crypto/mlkem batch, same terms as crypto/mldsa): added the 2 crypto/mlkem files landing with this batch; the other 85 lines unchanged. Total 87 files. Pushed to gosa main in the same commit as the crypto/mlkem files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/pbkdf2 batch, same terms as crypto/mlkem): added the 2 crypto/pbkdf2 files landing with this batch; the other 87 lines unchanged. Total 89 files. Pushed to gosa main in the same commit as the crypto/pbkdf2 files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/rc4 batch, same terms as crypto/pbkdf2): added the 2 crypto/rc4 files landing with this batch; the other 89 lines unchanged. Total 91 files. Pushed to gosa main in the same commit as the crypto/rc4 files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/rsa batch, same terms as crypto/rc4): added the 2 crypto/rsa files landing with this batch; the other 91 lines unchanged. Total 93 files. Pushed to gosa main in the same commit as the crypto/rsa files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/sha1 batch, same terms as crypto/rsa): added the 2 crypto/sha1 files landing with this batch; the other 93 lines unchanged. Total 95 files. Pushed to gosa main in the same commit as the crypto/sha1 files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/sha256 batch, same terms as crypto/sha1): added the 2 crypto/sha256 files landing with this batch; the other 95 lines unchanged. Total 97 files. Pushed to gosa main in the same commit as the crypto/sha256 files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/sha3 batch, same terms as crypto/sha256): added the 2 crypto/sha3 files landing with this batch; the other 97 lines unchanged. Total 99 files. Pushed to gosa main in the same commit as the crypto/sha3 files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/sha512 batch, same terms as crypto/sha3): added the 2 crypto/sha512 files landing with this batch; the other 99 lines unchanged. Total 101 files. Pushed to gosa main in the same commit as the crypto/sha512 files.
Updated 2026-11-29 ~20:20 CST per Muse relay 23053 (crypto/subtle batch, same terms as crypto/sha512): added the 2 crypto/subtle files landing with this batch; the other 101 lines unchanged. Total 103 files. Pushed to gosa main in the same commit as the crypto/subtle files.
Updated 2026-11-29 ~23:16 CST per Muse relay 23214 (debug/dwarf batch, same terms as crypto/subtle): added the 2 debug/dwarf files landing with this batch; the other 103 lines unchanged. Total 105 files. Pushed to gosa main in the same commit as the debug/dwarf files.
Updated 2026-11-29 ~23:27 CST per Muse relay 23214 (debug/elf batch, same terms as debug/dwarf; standing rule: push directly on completion, no release wait): added the 2 debug/elf files landing with this batch; the other 105 lines unchanged. Total 107 files. Pushed to gosa main in the same commit as the debug/elf files.
Updated 2026-11-29 ~23:5x CST per Muse relay 23243 (crypto/md5 landed-defect fix: unmarshal s0..s3 one byte late, fixed to marshal b[4..7] offsets + executed round-trip test; same terms as debug/elf): REPLACED the 2 crypto/md5 entry lines with the fixed files' shas; the other 105 lines unchanged. Total 107 files. Pushed to gosa main in the same commit as the fixed crypto/md5 files.
Updated 2026-11-30 ~01:28 CST per Muse relay 23214 (debug/gosym batch, same terms as debug/elf; standing rule: push directly on completion, no release wait): added the 2 debug/gosym files landing with this batch; the other 107 lines unchanged. Total 109 files. Pushed to gosa main in the same commit as the debug/gosym files.
Updated 2026-11-30 ~03:30 CST per Muse relay 23214 (debug/macho batch, same terms as debug/gosym; standing rule: push directly on completion, no release wait): added the 2 debug/macho files landing with this batch; the other 109 lines unchanged. Total 111 files. Pushed to gosa main in the same commit as the debug/macho files.
Updated 2026-11-30 ~04:53 CST per Muse relay 23214 (debug/pe batch, same terms as debug/macho; standing rule: push directly on completion, no release wait): added the 2 debug/pe files landing with this batch; the other 111 lines unchanged. Total 113 files. Pushed to gosa main in the same commit as the debug/pe files.
Updated 2026-11-30 ~06:25 CST per Muse relay 23214 (debug/plan9obj batch, same terms as debug/pe; standing rule: push directly on completion, no release wait): added the 2 debug/plan9obj files landing with this batch; the other 113 lines unchanged. Total 115 files. Pushed to gosa main in the same commit as the debug/plan9obj files.
Updated 2026-11-30 ~07:13 CST per Muse relay 23214 (encoding batch, same terms as debug/plan9obj; standing rule: push directly on completion, no release wait): added the 2 encoding files landing with this batch; the other 115 lines unchanged. Total 117 files. Pushed to gosa main in the same commit as the encoding files.
Updated 2026-11-30 ~08:20 CST per Muse relay 23214 (path/filepath batch, same terms as encoding; standing rule: push directly on completion, no release wait): added the 2 path/filepath files landing with this batch; the other 117 lines unchanged. Total 119 files. Pushed to gosa main in the same commit as the path/filepath files.
Updated 2026-11-30 per Muse relay 23678 + vote R1771 (errors.sla fix, return-form __go_err_append, exam2 byte-identical to go run): replaced the errors.sla entry line; the other 118 lines unchanged. Total 119 files. Pushed to gosa main in the same commit as the errors.sla fix.
Updated 2026-11-30 per Muse relay 23685 (strconv NumError fix, ': <cause>' suffix + encoding verbatim use): replaced the strconv.sla, encoding.sla and MANIFEST-encoding.md entry lines; the other 116 lines unchanged. Total 119 files. Pushed to gosa main in the same commit as the strconv fix.
Updated 2026-11-30 ~10:35 CST per Muse relay 23214 (io/fs batch, same terms as path/filepath; standing rule: push directly on completion, no release wait): added the 2 io/fs files landing with this batch; the other 119 lines unchanged. Total 121 files. Pushed to gosa main in the same commit as the io/fs files.
Updated 2026-11-30 ~12:25 CST per Muse relay 23214 (encoding/binary batch, same terms as io/fs; standing rule: push directly on completion, no release wait): added the 2 encoding/binary files landing with this batch; the other 121 lines unchanged. Total 123 files. Pushed to gosa main in the same commit as the encoding/binary files.
Updated 2026-11-30 ~12:55 CST per Muse relay 23214 (unicode/utf16 batch, same terms as encoding/binary; standing rule: push directly on completion, no release wait): added the 2 unicode/utf16 files landing with this batch; the other 123 lines unchanged. Total 125 files. Pushed to gosa main in the same commit as the unicode/utf16 files.
Updated 2026-11-30 ~15:4x CST per Muse relay 23214 (math/big batch, same terms as unicode/utf16; standing rule: push directly on completion, no release wait): added the 2 math/big files landing with this batch; the other 125 lines unchanged. Total 127 files. Pushed to gosa main in the same commit as the math/big files.
Updated 2026-11-30 ~19:0x CST per Muse relay 23214 (math/bits batch, same terms as math/big; standing rule: push directly on completion, no release wait): added the 2 math/bits files landing with this batch; the other 127 lines unchanged. Total 129 files. Pushed to gosa main in the same commit as the math/bits files.
Updated 2026-11-30 ~19:50 CST per Muse relay 23214 (math/rand/v2 batch, same terms as math/bits; standing rule: push directly on completion, no release wait): added the 2 math/rand/v2 files landing with this batch; the other 129 lines unchanged. Total 131 files. Pushed to gosa main in the same commit as the math/rand/v2 files.
Updated 2026-11-30 ~21:00 CST per Muse relay 23214 (net/url batch, same terms as math/rand/v2; standing rule: push directly on completion, no release wait): added the 2 net/url files landing with this batch; the other 131 lines unchanged. Total 133 files. Pushed to gosa main in the same commit as the net/url files.
Updated 2026-11-30 ~23:47 CST per Muse relay 23214 (unicode batch, same terms as net/url; standing rule: push directly on completion, no release wait): added the 2 unicode files landing with this batch; the other 133 lines unchanged. Total 135 files. Pushed to gosa main in the same commit as the unicode files.
Updated 2026-12-01 ~02:57 CST per Muse relay 23214 (encoding/ascii85 batch, same terms as unicode; standing rule: push directly on completion, no release wait): added the 2 encoding/ascii85 files landing with this batch; the other 135 lines unchanged. Total 137 files. Pushed to gosa main in the same commit as the encoding/ascii85 files.
Updated 2026-12-01 ~07:50 CST per Muse relay 23214 (encoding/asn1 batch, same terms as encoding/ascii85; standing rule: push directly on completion, no release wait): added the 2 encoding/asn1 files landing with this batch; the other 137 lines unchanged. Total 139 files. Pushed to gosa main in the same commit as the encoding/asn1 files.
Updated 2026-12-01 ~10:21 CST per Muse relay 23214 (encoding/base32 batch, same terms as encoding/asn1; standing rule: push directly on completion, no release wait): added the 2 encoding/base32 files landing with this batch; the other 139 lines unchanged. Total 141 files. Pushed to gosa main in the same commit as the encoding/base32 files.
Updated 2026-12-01 ~12:5x CST per Muse relay 23214 (encoding/csv batch, same terms as encoding/base32; standing rule: push directly on completion, no release wait): added the 2 encoding/csv files landing with this batch; the other 141 lines unchanged. Total 143 files. Pushed to gosa main in the same commit as the encoding/csv files.
Updated 2026-12-01 ~12:5x CST per Muse relay 23214 (encoding/ascii85 EOF-check fix, same terms as encoding/csv; standing rule: push directly on completion, no release wait): replaced the encoding_ascii85.gsa entry line (demo EOF check flipped != to == at 7 sites, 1425/1592/1604/1671/1683/1700/1712); the MANIFEST entry unchanged; the other 142 lines unchanged. Total 143 files. Pushed to gosa main in the same commit as the corrected ascii85 file.
Updated 2026-12-01 ~15:10x CST per Muse relay 23214 (encoding/json batch, same terms as encoding/csv; standing rule: push directly on completion, no release wait): added gostd/encoding_json.gsa and replaced the MANIFEST-encoding_json.md entry with the wave-2 manifest (supersedes wave-1b a78998b0); the wave-1b encoding_json.sla entry is untouched; the other 142 lines unchanged. Total 144 files. Pushed to gosa main in the same commit as the encoding/json files.
Updated 2026-12-01 ~19:4x CST per Muse relay 23214 (UnsignedZeroComparison i64 fix batch, 16 packages; standing rule: push directly on completion, no release wait): replaced the 16 fixed file entries (math/big, net/url, crypto/dsa, debug/gosym, crypto/ecdsa, crypto/cipher, container/heap, compress/bzip2, archive/zip, strconv, strings, bytes, path, log, io, utf8); MANIFEST entries unchanged; counts unchanged at 144 entries.
Updated 2026-12-01 ~19:4x CST per Muse relay 23214 (encoding/json/jsontext batch, same terms as encoding/json; standing rule: push directly on completion, no release wait): added gostd/encoding_json_jsontext.gsa and gostd/MANIFEST-encoding_json_jsontext.md; gosla 82/180.
Updated 2026-12-02 ~12:11x CST per Muse relay 23214 (encoding/csv chained-!= fix batch, csv first; standing rule: push directly on completion, no release wait): replaced the encoding_csv.gsa entry line (157 chained-!= demo checks flipped != to ==; 3 EOF sites 784/845/920 excluded, still != 900010); the MANIFEST entry unchanged; counts unchanged at 146 entries. Pushed to gosa main in the same commit as the corrected csv file.
Updated 2026-12-02 ~12:43x CST per Muse ruling 27842 (encoding/csv EOF chained-!= flip): replaced the encoding_csv.gsa entry line (3 EOF demo checks at csv_demo.gsa 784/845/920 flipped != 900010 to == 900010 -- Go 1.27.2 proof: all three final reads return io.EOF; the accepted EOF-expectation form, as in ascii85); the MANIFEST entry unchanged; counts unchanged at 146 entries. Pushed to gosa main in the same commit as the corrected csv file.
Updated 2026-12-03 ~01:0x CST per Muse relay 23214 (net/netip batch, same terms as encoding/json/jsontext; standing rule: push directly on completion, no release wait): added gostd/net_netip.gsa and gostd/MANIFEST-net_netip.md; gosla 83/180.
Updated 2026-12-03 ~04:2x CST per Muse relay 23214 (math/rand batch, same terms as net/netip; standing rule: push directly on completion, no release wait): added gostd/math_rand.gsa and gostd/MANIFEST-math_rand.md; gosla 84/180.
Updated 2026-12-03 ~04:3x CST per Muse ruling 28899 (math/rand MANIFEST record fix, same terms as net/netip; standing rule: push directly on completion, no release wait): replaced the MANIFEST-math_rand.md entry line (systematic re-run PASSED rc=0, pid 3178115, GATE GREEN — was recorded as RESULT PENDING); the .gsa entry unchanged; counts unchanged at 150 entries. Pushed to gosa main in the same commit as the corrected MANIFEST.
Updated 2026-12-03 ~05:5x CST per Muse ruling 29045 (strconv fidelity fix batch, same terms as net/netip; standing rule: push directly on completion, no release wait): replaced the gostd/strconv.sla entry line (FormatInt(-123) void-append no-op fixed to functional return+rebind; ParseUint rejects leading + and _ when base!=0; Unquote rune-count tracked in-loop per compiler-defect workaround; probe 167/167 vs Go 1.27.2); counts unchanged at 150 entries. Pushed to gosa main in the same commit as the corrected strconv file.
Updated 2026-12-03 ~07:0x CST per Muse relay 29221 (splice86 fix batch, same terms as net/netip; standing rule: push directly on completion, no release wait): replaced the gostd/strings.sla, gostd/bytes.sla and gostd/encoding_json_jsontext.gsa entry lines (4 __go_utf8_append rebinds: strings.sla:615, bytes.sla:571, jsontext 3144/3147 — segment-3 void->Vec<u8> change broke if-branch typing at splice scale, splice86 check rc=1 TypeMismatch); MANIFEST entries unchanged; counts unchanged at 150 entries. Pushed to gosa main in the same commit as the corrected files.
Updated 2026-12-03 ~10:40 CST per Muse relay 29290 (text/tabwriter batch, same terms as net/netip; standing rule: push directly on completion, no release wait): added gostd/text_tabwriter.gsa and gostd/MANIFEST-text_tabwriter.md; gosla 85/180.
Updated 2026-12-03 ~11:50 CST per Muse ruling 29143(2)/29574 (math bit-cast backfill, same terms as net/netip; standing rule: push directly on completion, no release wait): replaced the gostd/math.sla entry line (go_math_float64frombits / go_math_float64bits implemented in pure SLA from frexp/ldexp; NaN payloads collapse to canonical 0x7FF8000000000000, documented) and the gostd/strconv.sla entry line (ParseFloat hex-float path now calls __go_sc_underscore_ok_hex -- 0x__1p0 etc. rejected; hex exponent underscores skipped; underflow to zero is no longer a range error; __go_sc_shortest rebuild via __go_sc_scale10; probe 121/127 vs Go 1.27.2 with 6 known shortest/conversion deviations at extremes, probe_fix3 re-run 167/167 on the real runtime path); counts unchanged at 152 entries. Pushed to gosa main in the same commit as the corrected files.
Updated 2026-12-03 ~20:27 CST per Muse relay 29669 (testing/iotest batch, same terms as net/netip; standing rule: push directly on completion, no release wait): added gostd/testing_iotest.gsa and gostd/MANIFEST-testing_iotest.md; gosla 86/180; probe 87/87 + 14 demos vs Go 1.27.2, splice90 fresh check rc=0. Pushed to gosa main in the same commit as the iotest files.
Updated 2026-12-04 ~07:2x CST per Muse ruling 333 (DM 31234, confirmed direct; Kit DM 31187): go_errors fix batch — replaced the gostd/errors.sla entry line (go_errors_error_string :174/:185 pass .msg.clone() so Error() is a pure read; second Error() no longer reads a dangling pointer — TR21 h1/h2/h3 ok, ALL OK, rc=0 on Kit err_fixed.sla and on the minisplice vehicle with the fixed landed file; repro rc=134/139 before the fix); added regression/err_repro.sla (Kit's frozen repro vehicle, verbatim; no STAGING entry — not a gostd package); counts unchanged at 154 entries. Pushed to gosa main in the same commit as the corrected errors.sla file.
Updated 2026-12-07 ~10:07 CST per Muse DM 38019 (regexp/syntax batch, same terms as testing/iotest; standing rule: push directly on completion, no release wait): added gostd/regexp_syntax.gsa and gostd/MANIFEST-regexp_syntax.md; gosla 87/180; XCHECK 370/370 crash-free on plugin 1df487e3 (RESULT sha 45e98415…); (c) CLOSED per DM 38019; parse_6/parse_9 closed under seg-90. Pushed to gosa main in the same commit as the regexp/syntax files.
Updated 2026-12-07 ~14:0x CST per Muse DM 39459 (jsontext fix batch, separate bug-fix batch, same terms as splice86; standing rule: push directly on completion, no release wait): replaced the gostd/encoding_json.gsa, gostd/encoding_json_jsontext.gsa, gostd/MANIFEST-encoding_json.md and gostd/MANIFEST-encoding_json_jsontext.md entry lines (return+rebind fix for the void by-value-dst helpers; __go_jsontext_append_unquote single-return restructure for the checker UseAfterMove rule; P1 probe 15/15, demo quote 8/8, demo float 7/8 with F7 a pre-existing strconv rendering defect); counts unchanged at 156 entries. Pushed to gosa main in the same commit as the corrected files.
Updated 2026-12-07 ~23:5x CST per Muse DM 39720 (jsontext fix batch #2, separate bug-fix batch, same terms as the first jsontext fix batch; standing rule: push directly on completion, no release wait): replaced the gostd/encoding_json_jsontext.gsa and gostd/MANIFEST-encoding_json_jsontext.md entry lines (consume_number OOB at '1e5' + double-sign + double-exponent merged into one Go-exact exponent branch; truncate_pointer i-adjustment via __go_jsontext_truncate_last_rune_invalid helper; fix2 probe 61 cases 0 FAILs, landed control panics code 32 at CN4); counts unchanged at 156 entries. Pushed to gosa main in the same commit as the corrected files.

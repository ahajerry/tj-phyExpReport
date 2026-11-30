#import "base.typ": *
#import "charts.typ": *
// Permit long original decimal strings to wrap inside their own table cell.
#let reading(key, i) = text(report.fields.at(ix(key, i), default: "").clusters().join("\u{200b}"))
#let result(key) = {
  let raw = report.fields.at(key, default: "")
  let parts = raw.split(regex("[eE]"))
  if parts.len() == 2 { $#text(parts.at(0)) times 10^(#text(str(int(parts.at(1)))))$ }
  else { text(raw) }
}


#show: report-layout
#cover()
#section[实验目的]
学习光栅光谱仪的使用，测量汞灯和 LED 谱线的半高宽与相干长度，测量氢原子巴尔末线系并用最小二乘法求里德伯常数，可选研究氢氘同位素位移。
#section[实验原理]
单条谱线强度在峰值波长 $lambda_0$ 处达到最大。取峰值强度一半在左右最近交点处的波长 $lambda_1$、$lambda_2$，半高全宽 $Delta lambda=lambda_2-lambda_1$，按讲义相干长度 $Delta L=lambda_0^2/Delta lambda$。网站在实测点间作线性插值，不外推缺失半高交点，也不擅自扣除未提供的背景。

巴尔末线系满足 $1/lambda=R_H(1/4-1/n^2)$，n 为大于 2 的上能级。报告将 $1/lambda$ 对 $1/4-1/n^2$ 带截距拟合，以斜率求 R；保留截距检查波长校准与模型偏差。讲义式(6)下印参考值为 #result("reference_rydberg_m_inv") /m，比较时使用实填参考值，不自动替换。

如测同一跃迁氢氘波长，令 $q=lambda_H/lambda_D$、$k=M_D/M_p$，由约化质量关系得 $M_p/m_e=(1-q/k)/(q-1)$。k 是实填核质量比或明确采用的近似，不能把假定的核质量比当成独立测量结果。
#section[实验仪器]
WDS 系列多功能光栅光谱仪、光电倍增管及接收系统、汞灯、LED 和氢氘灯、采集软件。测量前用已知谱线检查波长校准，结合信号强弱选择增益和狭缝宽度。
#section[实验内容]
分别扫描选定的一条汞灯谱线和 LED 谱线，范围应覆盖峰两侧的半高位置，保存实测强度分布；测量氢灯巴尔末谱线的波长及强度。灯切换时切断电源，光电倍增管加有负高压时避免强光照射，结束前将负高压归零。可选氢氘位移需确认两条线属于同一跃迁。
#section[数据记录与处理]
#for (key,title) in (("mercury","汞灯选定谱线"),("led","LED 谱线")) {
 subsection(text(title))
 report-table(header:([波长/nm],[实测强度]),rows:range(1,count(key+"_wavelength_nm")+1).map(i=>(reading(key+"_wavelength_nm",i),reading(key+"_intensity",i))))
 plot(((points:points(key+"_points"),label:[实测扫描]),(points:points(key+"_half_line"),label:[半高交点],color:red)),x-label:[波长/nm],y-label:[强度/仪器相对单位])
 [峰值波长 #result(key+"_peak_nm") nm，左右半高交点 #result(key+"_left_nm")、#result(key+"_right_nm") nm，半高全宽 #result(key+"_fwhm_nm") nm，相干长度 #result(key+"_coherence_um") μm。]
 parbreak()
}
#subsection[氢灯巴尔末线系]
#report-table(size:8*tpt,inset:3*tpt,header:([n],[波长/nm],[强度],[$1/4-1/n^2$],[波数/(1/m)],[逐线R/(1/m)]),rows:range(1,count("balmer_n")+1).map(i=>(reading("balmer_n",i),reading("balmer_wavelength_nm",i),reading("balmer_intensity",i),reading("balmer_x",i),reading("balmer_wavenumber",i),reading("balmer_rydberg",i))))
#plot(((points:points("rydberg_points"),label:[实测点],line:false),(points:points("rydberg_line"),label:[带截距拟合],marks:false,color:red)),x-label:[$1/4-1/n^2$],y-label:[波数/(1/m)])
#plot(((points:points("balmer_lines"),label:[谱线分布],marks:false),),x-label:[波长/nm],y-label:[实测谱线强度])
R=(#result("rydberg_result") ± #result("rydberg_u")) /m，截距 #result("rydberg_intercept") /m，百分差 #result("rydberg_error_percent")%。
#if count("isotope_h_nm")>0 {
 subsection[氢氘同位素位移（实际选做）]
 report-table(size:8*tpt,inset:3*tpt,header:([λH/nm],[λD/nm],[核质量比k],[位移/nm],[质子/电子质量比]),rows:range(1,count("isotope_h_nm")+1).map(i=>(reading("isotope_h_nm",i),reading("isotope_d_nm",i),reading("nuclear_mass_ratio",i),reading("isotope_shift_nm",i),reading("proton_electron_ratio",i))))
}
#section[讨论与分析]
半高宽取相对零强度的峰值一半，未自动扣背景；若有明显背景，应在实验软件中完成有依据的校正并保留原始扫描。有限波长步长和狭缝展宽影响半高宽，插值不能恢复仪器未分辨的信息。多峰重叠时应重新选择单谱线区间，不能仅凭程序找到交点确认单峰。

R 的标准不确定度只含回归残差，未计波长校准、空气与真空波长差、谱线识别和共用零点误差；氢氘质量比推算对微小位移极敏感，未自动给出完整不确定度。请结合增益、狭缝、信噪比、谱线强弱和校准记录评价结果。
#reflection()
#section[实验结论]
汞灯及 LED 相干长度分别为 #result("mercury_coherence_um")、#result("led_coherence_um") μm，氢灯里德伯拟合常数 #result("rydberg_result") /m。应结合半高宽定义、分辨力和波长校准说明结果范围，未测同位素位移时不声明完成该拓展。
#records()

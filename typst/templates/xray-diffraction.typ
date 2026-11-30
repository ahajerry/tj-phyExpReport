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
了解 X 射线产生、特征谱与连续谱，验证布拉格衍射，测定 LiF 晶面间距，并比较加 Zr 滤片前后铝片的吸收特性。
#section[实验原理]
布拉格条件为 $2d sin(theta)=n lambda$。NaCl 的晶格常数 a=2d=#f("nacl_lattice_pm") pm，故 $lambda=a sin(theta)/n$。已知钼 Kα 波长 #f("alpha_reference_pm") pm，LiF 晶面间距 $d=n lambda/(2 sin(theta))$。输入角度是靶台相对晶面的 θ；耦合扫描中探测器转角为 2θ，不能混用。

吸收满足 $I=I_0 exp(-mu x)$，透射因数 $T=I/I_0$，$ln(T)=-mu x$。每组用首行零厚度计数率作各自基线；带截距拟合 lnT 对厚度，线衰减系数为斜率的负值。逐点 $mu_i=-ln(T_i)/x_i$ 只在非零厚度时定义。
#section[实验仪器]
莱宝 55481 型 X 射线实验仪、钼靶 X 光管、测角器、G-M 计数管、NaCl 与 LiF 晶体、铝吸收片、Zr 滤片及采集软件。
#section[实验内容]
按讲义用 NaCl 一级峰调校零点后记录多级 Kα、Kβ 峰；更换 LiF 后读取 Kα 峰。分别在无滤片及加 Zr 滤片条件下测量零厚度和不同铝厚度的平均计数率。各条件的计数时间可不同，应使用计数率而非混合总计数。保存真实衍射扫描曲线作为附件。

测量时关闭铅玻璃门并遵守仪器联锁，不绕过防护。晶体易碎、易潮解，用手套仅接触边缘，实验后放回干燥器；不测量时及时关闭高压。
#section[数据记录与处理]
#subsection[NaCl 衍射]
#report-table(size:8*tpt,inset:3*tpt,header:([n],[Kα角/°],[Kβ角/°],[λKα/pm],[λKβ/pm]),rows:range(1,count("nacl_order")+1).map(i=>(reading("nacl_order",i),reading("nacl_alpha_deg",i),reading("nacl_beta_deg",i),reading("nacl_alpha_pm",i),reading("nacl_beta_pm",i))))
Kα 平均波长 #result("alpha_mean") pm、参考 #f("alpha_reference_pm") pm、百分差 #result("alpha_error_percent")%；Kβ 平均波长 #result("beta_mean") pm、参考 #f("beta_reference_pm") pm、百分差 #result("beta_error_percent")%。
#subsection[LiF 晶面间距]
#report-table(header:([n],[Kα角/°],[晶面间距/pm]),rows:range(1,count("lif_order")+1).map(i=>(reading("lif_order",i),reading("lif_alpha_deg",i),reading("lif_spacing_pm",i))))
平均晶面间距 #result("lif_spacing_mean") pm；均值标准不确定度（仅各级结果离散性）#result("lif_spacing_u") pm。
#subsection[铝片吸收]
#for (key,title) in (("bare","无滤片"),("zr","加 Zr 滤片")) {
 subsection(text(title))
 report-table(size:8*tpt,inset:3*tpt,header:([厚度/mm],[计数率/(1/s)],[T=I/$I_0$],[lnT],[逐点μ/(1/mm)]),rows:range(1,count(key+"_thickness_mm")+1).map(i=>(reading(key+"_thickness_mm",i),reading(key+"_rate_s",i),reading(key+"_transmission",i),reading(key+"_log_t",i),if i==1 { [—] } else { reading(key+"_mu_mm_inv",i) })))
 [拟合线衰减系数 #result(key+"_mu_fit_mm_inv") /mm，即 #result(key+"_mu_fit_cm_inv") /cm；截距 #result(key+"_intercept")、$R^2=$#result(key+"_r2")。]
 parbreak()
}
#plot(((points:points("bare_points"),label:[无滤片],line:false),(points:points("bare_line"),label:[无滤片拟合],marks:false),(points:points("zr_points"),label:[Zr滤片],line:false,color:red),(points:points("zr_line"),label:[Zr滤片拟合],marks:false,color:red)),x-label:[铝片厚度/mm],y-label:[lnT])
#section[讨论与分析]
连续谱及多波长混合会使有效衰减系数随厚度变化；Zr 滤片改变谱组成。报告保留全部实测点，不强制计数率单调或拟合斜率为负，出现 T>1 或负衰减系数时应检查计数波动、基线、漂移和背景。lnT 的普通最小二乘拟合未按泊松计数或共用 $I_0$ 的相关性加权，不能当作完整统计误差预算。

波长及晶面间距的均值不确定度只描述各级结果的离散性，未计测角零点、有限角分辨力、晶体间距参考误差及谱线宽度。请比较不同级次、两种滤光条件和实际扫描曲线，讨论零点与峰位估读对结果的影响。
#reflection()
#section[实验结论]
得到钼靶 Kα、Kβ 平均波长 #result("alpha_mean")、#result("beta_mean") pm，LiF 平均晶面间距 #result("lif_spacing_mean") pm；无滤片和加 Zr 滤片的拟合衰减系数分别为 #result("bare_mu_fit_mm_inv")、#result("zr_mu_fit_mm_inv") /mm。结论须结合原始曲线、计数条件及模型适用性据实评价。
#records()

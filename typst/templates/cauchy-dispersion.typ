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
学习分光计调节，用最小偏向角测三棱镜折射率，验证正常色散区域的三参数科希方程并求色散率。
#section[实验原理]
本表使用讲义外转角法：双游标转角均值为 $alpha=((theta_1-theta_2)+(theta'_1-theta'_2))/2$，顶角 $A=180 degree-overline(alpha)$。程序按 360° 周期处理跨零，并取每个游标的较小转角；这不是反射法的半角公式，不能混填另一种方法的数据。

最小偏向角为 δ 时，$n=sin((A+delta)/2)/sin(A/2)$。用双游标读数分别计算转角再平均，可减小偏心影响。波长输入 nm；拟合时转为 μm，使用 $n=a+b/lambda^2+c/lambda^4$，因此 b、c 的单位分别为 μm²、$upright("μm")^4$。为改善数值条件，对 $x=1/lambda^2$ 中心化后用十进制三参数最小二乘求解，随后变换回 a、b、c。
#section[实验仪器]
分光计、平行光管、望远镜、载物台、三棱镜和汞灯。单次游标读数误差限按实际仪器填写，本次为 #f("vernier_error_arcmin") 角分。
#section[实验内容]
粗调仪器水平，完成自准直和消视差；按外转角法重复测顶角，再记录各谱线折返位置的双游标示数。移走棱镜读取入射方向。调整时先松开止动螺钉，细调前锁紧，保护棱镜光学面，跨零读数须保持同一游标配对关系。
#section[数据记录与处理]
#subsection[顶角]
#report-table(size:8*tpt,inset:3*tpt,header:([位置1游标1/°],[位置1游标2/°],[位置2游标1/°],[位置2游标2/°],[α/°],[A/°]),rows:range(1,count("apex_1_deg")+1).map(i=>(reading("apex_1_deg",i),reading("apex_1p_deg",i),reading("apex_2_deg",i),reading("apex_2p_deg",i),reading("apex_alpha",i),reading("apex_value",i))))
平均顶角 A=(#result("apex_mean") ± #result("apex_u"))°。
#subsection[最小偏向角与折射率]
#report-table(size:8*tpt,inset:3*tpt,header:([波长/nm],[入射游标1/°],[入射游标2/°],[谱线游标1/°],[谱线游标2/°],[δ/°]),rows:range(1,count("wavelength_nm")+1).map(i=>(reading("wavelength_nm",i),reading("initial_1_deg",i),reading("initial_2_deg",i),reading("line_1_deg",i),reading("line_2_deg",i),reading("minimum_deviation_deg",i))))
#report-table(size:8*tpt,inset:3*tpt,header:([波长/nm],[n],[u(n)],[1/λ² / $upright("μm")^(-2)$],[拟合n],[残差],[dn/dλ / $upright("nm")^(-1)$]),rows:range(1,count("wavelength_nm")+1).map(i=>(reading("wavelength_nm",i),reading("refractive_index",i),reading("refractive_index_u",i),reading("inverse_lambda_um2",i),reading("fitted_index",i),reading("index_residual",i),reading("dispersion_per_nm",i))))
#plot(((points:points("dispersion_points"),label:[实测折射率],line:false),(points:points("dispersion_curve"),label:[科希拟合],marks:false,color:red)),x-label:[波长/nm],y-label:[折射率])
拟合 a=#result("cauchy_a")，b=#result("cauchy_b") μm²，c=#result("cauchy_c") $upright("μm")^4$；对应回归标准不确定度 #result("cauchy_a_u")、#result("cauchy_b_u") μm²、#result("cauchy_c_u") $upright("μm")^4$，$R^2=$#result("cauchy_r2")。
#section[讨论与分析]
游标误差限按均匀分布除以 √3 并换算成度。顶角不确定度合成重复测量均值标准不确定度与游标贡献，后者视为共用校准项不随重复次数减小。最小偏向角的四个原始读数分别传播后，结合 n 对 A、δ 的偏导求 u(n)，角度灵敏度内部使用弧度。

三参数回归为非加权最小二乘；系数不确定度来自残差方差及完整三参数协方差，不等于包含共用顶角、读数系统误差与波长误差的完整预算。共用顶角导致各折射率相关，未在本拟合中作广义最小二乘。正常色散应结合曲线趋势、残差和系数判断，不强行把负拟合系数改成正数；不得向实测波长范围外作无依据外推。

请讨论双游标如何减小偏心差、棱镜放置和最小偏向判别的影响，并据实提出其他测顶角方法及光栅参数、分辨率等拓展方案。
#reflection()
#section[实验结论]
得到顶角 #result("apex_mean")°，科希系数 a=#result("cauchy_a")、b=#result("cauchy_b") μm²、c=#result("cauchy_c") $upright("μm")^4$。色散率见逐线数据表；是否支持正常色散及三参数近似，应结合误差、波长区间和拟合残差据实评价。
#records()

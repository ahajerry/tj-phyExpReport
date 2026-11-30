#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
掌握WGD-8光栅光谱仪的波长校准与峰值读取，观察钠原子主、锐、漫线系的双重结构，计算扣背景强度比和相邻谱线的量子亏损，绘制由测量推导的能级跃迁示意，研究狭缝对谱形及分辨能力的影响。
#section[实验原理]
光栅将不同波长分开，光谱仪由光源、狭缝准直、分光、探测和采集系统组成，光栅方程及光谱分辨能力受衍射级次、有效刻线数、实际狭缝和光学像差影响。钠价电子受原子实屏蔽、极化和贯穿效应影响，光谱项近似 $T(n,l)=R/(n-delta_l)^2$；波数为上下光谱项之差。主线系nP→3S、锐线系nS→3P、漫线系nD→3P，主量子数及线系必须依据实际波段和谱线识别，不从波长最近理论值自动代填。

自旋轨道耦合使谱线产生精细结构。按讲义短/长波强度比，主线为2，锐线为1/2；漫线的两根长波成分难以分辨时应合并，其短波/长波合并强度比约1/2；高分辨的三个分量不能继续按两峰合并模型比较。峰高与积分面积、探测增益和背景处理必须一致，本报告按用户统一定义逐峰扣背景后取比，不把原始含背景峰高直接称为理论跃迁强度。

以实际采用的两个参考峰作线性波长校准，λ校=aλ原+b。两点只能确定a/b，无独立残差和校准不确定度。讲义步骤引用588.94nm，正文/图列约589.00nm，另有589.59nm长波线；本报告要求填写实际参考及在附件说明来源，不把冲突数值静默混用。双线均值采用讲义量子亏损例中的算术平均波长，再求波数，不是强度加权重心。

同一线系相邻上能级n和n+1，$Delta nu=R/(n-delta)^2-R/(n+1-delta)^2$。令有效主量子数n−δ=m+a，m为整数、$0<=a<1$；查表取同一行相邻a节点，按计算出的表端波数差线性插值，得a与δ=n−m−a。节点必须包围实际波数差，不能跨线系或跨非相邻n套公式。报告仍展示表端值和插值过程，而非以精确根替代课程查表法；插值误差随表格步长变化。
#section[实验仪器与操作]
WGD-8光栅光谱仪、钠灯、光电倍增管/探测器、计算机。钠灯预热10分钟，学习出入狭缝、扫描范围、步长与采集次数，先校准钠黄线再测其余峰。实际PMT电压 #f("pmt_voltage_v") V，不超过800V；结束时调至零、初始化光谱仪，再关灯关机。狭缝顺时针增大、逆时针减小，不能仅因看不清出射狭缝就忽略其影响。

实际强度定义编码 #f("intensity_mode")（1扣背景峰高、2扣背景积分面积），请在原始附件记录单位、曝光/采集次数、增益、狭缝及饱和检查。不同峰若改变增益或曝光，须先校正并注明，软件不自动猜测倍率。
#section[数据记录与处理]
#subsection[两点波长校准]
#report-table(header:([实测原始波长/nm],[本次采用参考/nm]),rows:(1,2).map(i=>(reading("calibration_raw_nm",i),reading("calibration_reference_nm",i))))
校准a=#result("na_calibration_slope")，b=#result("na_calibration_intercept_nm") nm；请在附件注明参考出处和校准有效范围，不据两点校准声称全波段误差为零。
#subsection[双重线原始测量及校准]
#report-table(size:7*tpt,inset:2*tpt,header:([组号],[线系],[n],[短原/nm],[长原/nm],[短信号],[长信号],[短背景],[长背景]),rows:range(1,count("doublet_id")+1).map(i=>(reading("doublet_id",i),reading("series_code",i),reading("upper_n",i),reading("short_raw_nm",i),reading("long_raw_nm",i),reading("short_signal",i),reading("long_signal",i),reading("short_background",i),reading("long_background",i))))
线系编码1主P→3S、2锐S→3P、3漫D→3P。漫线长波为两近邻分量的合并峰；其精确分量与狭缝情况见原始光谱附件。
#report-table(size:7.5*tpt,inset:2*tpt,header:([组号],[短校/nm],[长校/nm],[算术均值/nm],[均值波数/(1/cm)],[间隔/nm],[波数分裂/(1/cm)]),rows:range(1,count("doublet_id")+1).map(i=>(reading("doublet_id",i),reading("na_short_nm",i),reading("na_long_nm",i),reading("na_mean_nm",i),reading("na_wavenumber_cm",i),reading("na_splitting_nm",i),reading("na_splitting_cm",i))))
#report-table(header:([组号],[短净强度],[长净强度],[短/长],[讲义比值],[有符号偏差/%]),rows:range(1,count("doublet_id")+1).map(i=>(reading("doublet_id",i),reading("na_short_net",i),reading("na_long_net",i),reading("na_ratio",i),reading("na_ratio_theory",i),reading("na_ratio_error_pct",i))))
强度偏差仅为比值诊断，不包括探测器波长响应、非线性、相邻峰重叠及校准误差，不据此声称强度和定则已严格验证。
#subsection[量子亏损：相邻线系查表插值]
采用R=#f("rydberg_cm") 1/cm。每行从实际双线组引用n、n+1，上下两条均用其算术均值波长求波数差。
#report-table(size:8*tpt,header:([低n组号],[高n组号],[m],[a低],[a高],[实测Δν/1/cm],[表a低Δν],[表a高Δν],[插值a],[n−δ],[上轨道δ]),rows:range(1,count("defect_lower_id")+1).map(i=>(reading("defect_lower_id",i),reading("defect_upper_id",i),reading("defect_m",i),reading("defect_a_low",i),reading("defect_a_high",i),reading("na_defect_delta_cm",i),reading("na_table_at_low",i),reading("na_table_at_high",i),reading("na_interpolated_a",i),reading("na_effective_n",i),reading("na_quantum_defect",i))))
表端Δν直接按同一R和所查m/a节点公式算出，保留节点供核对；没有自动寻找或猜测m。细结构双线平均是本讲义近似，不把近似平均项当成精确J分辨能级。
#report-table(size:8*tpt,header:([插值行],[n上项/1/cm],[n+1上项/1/cm],[下项/1/cm],[下n=3轨道δ]),rows:range(1,count("defect_lower_id")+1).map(i=>(text(str(i)),reading("na_upper_term_cm",i),reading("na_next_term_cm",i),reading("na_lower_term_cm",i),reading("na_lower_quantum_defect",i))))
#for i in range(1,count("defect_lower_id")+1) {
 let lower=float(report.fields.at(ix("na_lower_term_cm",i)))
 let upper=float(report.fields.at(ix("na_upper_term_cm",i)))
 let next=float(report.fields.at(ix("na_next_term_cm",i)))
 let py(v)=0.3cm+v/lower*3.2cm
 block(width:11cm,height:4.6cm,breakable:false,above:8*tpt,below:8*tpt)[
  #set text(size:9*tpt)
  #for (v,label) in ((0,[电离极限0]),(next,[上能级n+1]),(upper,[上能级n]),(lower,[下能级n=3])) {
   place(top+left,dx:0.3cm,dy:py(v),line(length:5cm,stroke:0.5*tpt))
   place(top+left,dx:5.5cm,dy:py(v)-4pt,text(label))
  }
  #arrow((2cm,py(upper)),(2cm,py(lower)))
  #arrow((4cm,py(next)),(4cm,py(lower)))
  #place(top+left,dy:4cm,[第 #text(str(i)) 行推导的平均光谱项跃迁图；向下为负能量，间距按光谱项比例。])
 ]
}
#subsection[狭缝对谱形的影响]
#if count("slit_scan_id")==0 {[未输入选测扫描，请用实际光谱附件记录各狭缝宽度下的双线分辨及峰形，不自动绘制示例峰。]} else {
 let seen=()
 for i in range(1,count("slit_scan_id")+1) {
  let id=str(int(float(report.fields.at(ix("slit_scan_id",i)))))
  if not seen.contains(id) {
   seen.push(id)
   [扫描组 #text(id)，实际入射狭缝 #reading("slit_width_mm",i) mm。]
   plot(((points:points("na_slit_"+id+"_points"),label:[实际扫描]),),x-label:[校准波长/nm],y-label:[实际探测信号])
  }
 }
}
#section[讨论与分析]
分析主、锐、漫线系的能级结构与强度比差异，区分能级分裂和分辨不出的合并峰。说明量子亏损的原子实极化及贯穿解释、查表区间和细结构平均近似。结合实际狭缝、扫描步长、PMT电压和动态范围讨论仪器分辨能力，不从两根峰的位置间隔直接反推光栅有效刻线数。校准、峰位、强度及量子亏损尚未自动合成完整不确定度。
#reflection()
#section[实验结论]
据实际校准、双线、强度比和里德伯表插值结果填写结论，能级图是这些读数和近似模型的推导，不是独立能级测量。请附原始谱图、参考来源和各峰识别/分辨依据。
#records()

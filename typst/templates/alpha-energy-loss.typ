#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
了解金硅面垒探测器、α能谱仪和电荷灵敏放大器，选择适宜偏压；以三源刻度测未知峰能量，学习谱线辨识；按氦离子在铝及选测Mylar中的能损估计薄箔累计及单片厚度。
#section[实验原理]
反偏半导体结的灵敏区中，粒子损失能量产生电子空穴对，电荷灵敏前放将收集电荷转换为脉冲，再由多道分析器给出能谱。本课装置为虚拟放射源模拟器配合数字多道，实际采集的是模拟信号；不将模拟器实验描述为亲自操作真实放射源。屏蔽、真空、窗厚与噪声等属于所模拟物理系统的条件，不能从一张模拟谱推断真实装置防护合格。

能量刻度$E=G d+E_0$，d为峰位道址，G为keV/道。本报告直接拟合能量对道址；讲义处理部分另说能量作横轴、道址作纵轴，与随后E=Gd+E0表达不一致，故明确采用原理式(3-5)方向，不能将反向最小二乘的倒数视为同一结果。已知三源Pu/Am/Cm的峰应选择与ROI匹配的谱线，峰位允许软件给出的非整数重心。

FWHM为最大峰计数一半处的全宽，能量宽度为G×FWHM道；相对分辨率为ΔE/E。改变偏压可能改变电荷收集和峰位，偏压曲线中的能量分辨率按本次刻度给表观值，须结合峰位平台、噪声和实际谱图选择，不能仅自动取最小百分数。不同增益/偏压条件改变后不得直接沿用已失效的刻度。

线性阻止本领$S=-dif E/dif x$，阻止截面$Sigma_e=S/N$。讲义经验式以E单位keV、截面单位eV/($10^15$atom/cm²)，令$A=A_1 E^(A_2)$，$B=A_3/(E/1000) ln(1+A_4/(E/1000)+A_5 E/1000)$，则$Sigma_e=A B/(A+B)$，适用于1keV–10MeV的氦离子。Al系数为(2.5,0.625,45.7,0.1,4.359)，原表已核对，不能使用OCR误识别数值。铝原子数密度$N=rho N_A/M$，课程$N_A=6.022 times 10^23$，输入密度g/cm³、摩尔质量g/mol后，$S=Sigma_e N times 10^(-15)$ eV/cm。

0片实测能量E入、n片后E出，ΔE=E入−E出。薄箔近似厚度ΔE/S(E入)，平均能量近似ΔE/S((E入+E出)/2)；较厚时用$Delta x=integral_(E_"出")^(E_"入") 1/S(E) dif E$。本报告以不大于10keV的小区间，对1/S作梯形积分，末段保留实际宽度。keV先乘1000成eV，cm乘10000成μm。再将累计积分厚度对累计片数带截距拟合，斜率给平均单片厚度，不强制截距为0或假定各片实际完全一致。

选测Mylar按C10H8O4，使用本次采用的整体密度及课程整数摩尔质量192g/mol，分子数密度乘各元素原子个数后求ΣNiσi；不把讲义末页相互不一致的元素密度数字混作整体密度。H/C/O的经验系数沿用表3-1。实际膜成分、密度或经验式偏差应在讨论中列明，未自动合成到拟合标准不确定度。
#section[实验仪器与操作]
放射源模拟器、多功能数字多道、配套软件与计算机。断电接线后开机，设241Am模拟源和金硅面垒探测器；10–120V范围逐点采集，固定其他设置，ROI覆盖目标峰且避免邻峰；保存各偏压谱图并记录峰位/FWHM。综合选择偏压 #f("selected_bias_v") V，随后三源刻度、未知源及0–7片铝箔均保持适当且一致的增益和几何条件。每次记录采集时间、计数、ROI及是否展宽，必要时延长计数；截图和实际导出谱附后。
#section[数据记录与处理]
#subsection[偏压选择]
#report-table(header:([偏压/V],[峰位/道],[FWHM/道],[表观分辨率/%]),rows:range(1,count("bias_voltage_v")+1).map(i=>(reading("bias_voltage_v",i),reading("bias_peak_channel",i),reading("bias_fwhm_channel",i),reading("alpha_bias_resolution_pct",i))))
#plot(((points:points("alpha_bias_peak_points"),label:[实测峰位]),),x-label:[偏压/V],y-label:[峰位/道])
#plot(((points:points("alpha_bias_resolution_points"),label:[表观分辨率]),),x-label:[偏压/V],y-label:[ΔE/E /%])
所选偏压 #f("selected_bias_v") V。请结合上述平台、分辨率及原谱解释选择，未自动替学生作最优偏压结论。
#subsection[三源能量刻度]
#report-table(header:([峰位d/道],[FWHM/道],[参考E/keV],[拟合E/keV],[能量FWHM/keV]),rows:range(1,count("cal_peak_channel")+1).map(i=>(reading("cal_peak_channel",i),reading("cal_fwhm_channel",i),reading("cal_energy_kev",i),reading("alpha_cal_energy_fit_kev",i),reading("alpha_cal_width_kev",i))))
#plot(((points:points("alpha_cal_points"),label:[三源参考],line:false),(points:points("alpha_cal_line"),label:[E对d拟合],marks:false,color:red)),x-label:[实际峰位d/道],y-label:[能量/keV])
E=Gd+E0，G=#result("alpha_cal_slope") keV/道，E0=#result("alpha_cal_intercept") keV；统计u(G)=#result("alpha_cal_slope_u") keV/道，u(E0)=#result("alpha_cal_intercept_u") keV，R²=#result("alpha_cal_r2")。不能仅把截距解释为唯一的探测器金窗损失，它也包含电子学零点等因素。
#subsection[未知源实测与候选谱线比较]
#report-table(header:([峰位/道],[FWHM/道],[能量/keV],[宽度/keV],[ΔE/E /%]),rows:range(1,count("unknown_peak_channel")+1).map(i=>(reading("unknown_peak_channel",i),reading("unknown_fwhm_channel",i),reading("alpha_unknown_energy_kev",i),reading("alpha_unknown_width_kev",i),reading("alpha_unknown_resolution_pct",i))))
#report-table(header:([人工候选],[所比较参考线/keV],[测量减参考百分差/%]),rows:range(1,count("unknown_peak_channel")+1).map(i=>(reading("alpha_unknown_candidate",i),reading("unknown_reference_kev",i),reading("alpha_unknown_error_pct",i))))
表中核素为人工比较后的候选，不是软件自动鉴定。须结合多峰结构、发射概率、能量刻度、统计与源厚度讨论，单峰接近参考能量不能排除其他核素。
#for (key,label) in (("al","铝箔"),("mylar","选测Mylar膜")) {
 subsection(text(label+"能损与厚度"))
 if count(key+"_layers")==0 {[本选测未提供实际数据，不生成厚度。]} else {
  if key=="al" {[采用密度 #f("al_density_g_cm3") g/cm³、摩尔质量 #f("al_molar_g_mol") g/mol。]} else {[采用整体密度 #f("mylar_density_g_cm3") g/cm³，成分C10H8O4。]}
  report-table(header:([片数],[峰位/道],[FWHM/道],[E/keV],[ΔE/keV]),rows:range(1,count(key+"_layers")+1).map(i=>(reading(key+"_layers",i),reading(key+"_peak_channel",i),reading(key+"_fwhm_channel",i),reading("alpha_"+key+"_energy_kev",i),reading("alpha_"+key+"_loss_kev",i))))
  report-table(header:([片数],[平均E/keV],[平均E处S/(eV/cm)],[入射近似/μm],[平均E近似/μm],[积分厚度/μm]),rows:range(1,count(key+"_layers")+1).map(i=>(reading(key+"_layers",i),reading("alpha_"+key+"_mean_energy_kev",i),reading("alpha_"+key+"_stopping_ev_cm",i),reading("alpha_"+key+"_thin_um",i),reading("alpha_"+key+"_mid_um",i),reading("alpha_"+key+"_integral_um",i))))
  if key=="al" {report-table(header:([片数],[平均能量处阻止截面/eV/($10^15$atom/cm²)]),rows:range(1,count("al_layers")+1).map(i=>(reading("al_layers",i),reading("alpha_al_cross_section",i))))}
  plot(((points:points("alpha_"+key+"_energy_points"),label:[实际能谱峰能量]),),x-label:[累计片数],y-label:[E/keV])
  plot(((points:points("alpha_"+key+"_thickness_points"),label:[积分厚度],line:false),(points:points("alpha_"+key+"_thickness_line"),label:[带截距拟合],marks:false,color:red)),x-label:[累计片数],y-label:[累计厚度/μm])
  [单片平均厚度（拟合斜率）#result("alpha_"+key+"_thickness_slope") μm，统计标准不确定度 #result("alpha_"+key+"_thickness_slope_u") μm，截距 #result("alpha_"+key+"_thickness_intercept") μm，R²=#result("alpha_"+key+"_thickness_r2")。共有0片基准和刻度误差会相关，未自动纳入完整不确定度；经验阻止本领与密度误差同样未计入。]
 }
}
#section[分析与讨论]
比较偏压对峰位平台、展宽和分辨率的影响，说明ROI及最佳偏压选择；比较三个厚度近似与积分随能损增加的差异，分析刻度、统计、薄膜不均匀和阻止经验式误差。课程讨论题包括斜入射路径L/cosθ以及金窗能损，须使用实际题设与量纲，不把模拟器曲线当真实放射源测量。
#reflection()
#section[实验结论]
根据实际采集给出所选偏压、刻度、未知源候选与证据、铝箔及已做选测的单片厚度；缺谱图或未做选测时如实注明。
#records()

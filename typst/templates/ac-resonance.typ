#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)={let v=report.fields.at(key,default:"");let a=v.split(regex("[eE]"));if a.len()==2 {$#text(a.at(0)) times 10^(#text(str(int(a.at(1)))))$} else {text(v)}}
#show: report-layout
#cover()
#section[实验目的]
测量RLC串联、并联幅频特性，观察谐振和品质因数；用LC谐振测小电容，以极板间距变化测空气近似真空介电常数，以同频恢复谐振测有机玻璃和聚四氟乙烯相对介电常数。
#section[实验原理]
串联谐振 $f_0=1/(2 pi sqrt(L C))$，谐振时电阻电压最大，带宽 $Delta f=f_2-f_1$，$Q=f_0/Delta f$；两侧半功率点的电压为峰值除以$sqrt(2)$，须在电源幅度一致的条件下实测。总阻抗为R与电感损耗电阻之和，谐振电压关系给 $R_L=R(U/U_R-1)$，$Q_L=U_L/U$，$Q_C=U_C/U$。带宽法与电压比、元件参数法相互比较，不强行令它们相等。

并联电感支路含串联损耗时 $f_0=sqrt(1/(L C)-(R_L/L)^2)/(2 pi)$，高Q下接近无损值。讲义的电流放大品质因数近似为 $Q=2 pi f_0 L/R_L$。实验扫频记录LC两端电压；外接电阻、源内阻及负载可影响电压曲线和带宽，带宽诊断不无条件等同支路本征Q。半功率点与谐振频率由现场加密扫频或波形判据读出，报告不把离散最大点伪作精确谐振点。

平板总电容 $C=epsilon_0 S_1/D+C_g$。由谐振频率求 $C=1/(4 pi^2 f^2 L)$，以pF对1/D(1/m)带截距拟合，斜率乘$10^(-12)/S_1$得F/m。截距保留附加电容，不能强制过原点。极板零位是六次刚电接触示值均值加校准值d0，D是实测示值减零位。

介质片面积小于极板面积时按讲义式(2-15)：
$ 1/epsilon_r=1-((D_2-D_1) D_2 S_1)/(t(D_1 S_2+(D_2-D_1) S_1)) $
其中厚度t、两间距单位一致，$S_1$为极板面积、$S_2$为圆片面积。保持频率不变移动极板恢复原谐振，要求放入前间距大于片厚。附加电容和边缘效应变化须足够小，不能省略小面积修正或默认片厚等于间距。
#section[实验仪器与操作]
DH4505交流电路综合实验仪、介电仪、测量盒、函数源和示波器。极板直径以实际值为准，讲义标称50.0±0.1mm；测量盒电感约10.5mH，必须输入实测值。各电压使用一致的有效值/峰值定义，保持源幅度，避免人体及引线干扰，屏蔽接线记录在附件。

极板接触点轻旋测六次；空气组取六个实际间距，讲义建议起始间距1.00–1.15mm、约0.200mm递增，逐点调谐读频率。相对介电常数组先在约2.10mm但大于片厚的位置调谐，再放入中心样片，保持频率，增大间距恢复谐振。不得划伤极板与样片。并联测介电常数为选测，适用高Q条件并记录接线。
#section[数据记录与处理]
#for (key,label) in (("series","串联"),("parallel","并联")) {
 subsection(text(label+"幅频曲线"))
 [R=#f(key+"_r_ohm") Ω，L=#f(key+"_l_mh") mH，C=#f(key+"_c_uf") μF。]
 report-table(header:([实际频率/Hz],[实测电压/V]),rows:range(1,count(key+"_frequency_hz")+1).map(i=>(reading(key+"_frequency_hz",i),reading(key+"_voltage_v",i))))
 plot(((points:points("ac_"+key+"_points"),label:[实测扫频]),),x-label:[频率/Hz],y-label:[实测电压/V])
 [实测谐振频率 #f(key+"_f0_hz") Hz，低侧 #f(key+"_f1_hz") Hz、高侧 #f(key+"_f2_hz") Hz；带宽 #result("ac_"+key+"_bandwidth") Hz，带宽法Q=#result("ac_"+key+"_q_bandwidth")，元件公式频率 #result("ac_"+key+"_f_theory") Hz。请用附件标出半功率电压读数及调谐判据；软件只检查频率顺序和扫频范围，不能替代现场确认。]
}
串联谐振总电压 #f("series_total_v") V，电阻 #f("series_ur_v") V，电感 #f("series_ul_v") V，电容 #f("series_uc_v") V；求得损耗电阻 #result("ac_series_loss_ohm") Ω，电压比Q分别 #result("ac_series_q_l")、#result("ac_series_q_c")，元件参数Q=#result("ac_series_q_theory")。并联电感实测损耗 #f("parallel_loss_ohm") Ω，支路近似Q=#result("ac_parallel_q_theory")；不能把并联外接电阻直接当电感损耗。
#subsection[零位与介电常数]
#report-table(header:([次序],[刚电接触示值/mm]),rows:range(1,7).map(i=>(text(str(i)),reading("contact_mm",i))))
接触均值 #result("ac_contact_mean_mm") mm，校准值 #f("zero_correction_mm") mm，零间距示值 #result("ac_zero_mm") mm。极板直径 #f("plate_diameter_mm") mm，面积 #result("ac_plate_area_m2") m²；介电仪实测电感 #f("dielectric_l_mh") mH。
#for (key,label) in (("air","串联法"),("parallel_air","并联选测")) {
 subsection(text(label))
 if count(key+"_position_mm")==0 {[未输入选测实测数据，不生成测量结论。]} else {
  report-table(size:8*tpt,header:([示数/mm],[D/mm],[1/D / 1/m],[频率/Hz],[C/pF]),rows:range(1,count(key+"_position_mm")+1).map(i=>(reading(key+"_position_mm",i),reading("ac_"+key+"_gap_mm",i),reading("ac_"+key+"_inverse_m",i),reading(key+"_frequency_hz",i),reading("ac_"+key+"_cap_pf",i))))
  plot(((points:points("ac_"+key+"_points"),label:[实测换算],line:false),(points:points("ac_"+key+"_line"),label:[带截距拟合],marks:false,color:red)),x-label:[极板间距倒数 / 1/m],y-label:[总电容/pF])
  [斜率 #result("ac_"+key+"_slope") pF·m，截距 #result("ac_"+key+"_intercept") pF，R²=#result("ac_"+key+"_r2")；介电常数 #result("ac_"+key+"_epsilon") F/m，斜率回归分量u=#result("ac_"+key+"_epsilon_u") F/m，与讲义参考$8.854187817 times 10^(-12)$ F/m相对误差 #result("ac_"+key+"_epsilon_error_pct")%。空气近似真空，未合成电感、极板直径、间距零位及环境的完整不确定度。]
 }
}
#subsection[相对介电常数]
#for (key,label) in (("pmma","有机玻璃"),("ptfe","聚四氟乙烯")) {
 subsection(text(label))
 report-table(header:([次序],[片厚/mm],[直径/mm]),rows:range(1,7).map(i=>(text(str(i)),reading(key+"_thickness_mm",i),reading(key+"_diameter_mm",i))))
 [平均片厚 #result("ac_"+key+"_thickness_mean") mm，平均直径 #result("ac_"+key+"_diameter_mean") mm，面积 #result("ac_"+key+"_area_m2") m²。保持频率 #f(key+"_fixed_frequency_hz") Hz；Y1=#f(key+"_y1_mm") mm、Y2=#f(key+"_y2_mm") mm；校准后D1=#result("ac_"+key+"_d1_mm") mm、D2=#result("ac_"+key+"_d2_mm") mm。按平均厚度与平均直径计算，相对介电常数 #result("ac_"+key+"_relative")。六次几何测量不代表六次独立调谐，不能据此生成六次调谐的统计误差。]
}
#section[讨论与分析]
结合实测曲线说明储能与损耗、谐振选择性及串并联的应用；并联总电流最小不意味着两支路电流最小。比较带宽Q与电压比、元件Q，讨论源内阻、元件频率依赖和半功率频率分辨率。检查极板平行性、零位修正、边缘效应及人体接近影响；说明相对介电常数公式的面积修正和同频条件。
#reflection()
#section[实验结论]
据实际扫频、半功率读数、拟合残差和几何记录填写结论，不默认仪器标称值就是实测值，不把未做并联拓展写为已完成。
#records()

#import "base.typ": *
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
用三线摆测悬盘、圆环及圆盘转动惯量，比较相近质量而质量分布不同的物体，并用对称圆柱组合验证平行轴定理。
#section[实验原理]
上下盘平行、三悬线等长且小角度纯扭转时，$J=g R r M T^2/(4pi^2 H)$。上、下三悬点各构成等边三角形，若边长分别为 b、a，则 $r=b/sqrt(3)$、$R=a/sqrt(3)$，它们不是圆盘半径。累计 n 周期计时 t 对应 $T=t/n$，不因主机“双周”设置再额外除以二。

载物后总惯量减去空悬盘实测惯量得到物体惯量。均匀悬盘、圆盘理论值为 $M D^2/8$，圆环为 $M(D_i^2+D_o^2)/8$。两个相同圆柱总质量为 $M_p$、直径为 $D_c$，按讲义 $d=(D_槽-D_c)/2$，理论组合惯量为 $M_p(D_c^2/8+d^2)$，不能将总质量再乘二，也不能把槽直径直接当质心距。
#section[实验仪器]
FD-CTP-C 型计算机实测物理实验仪、三线摆、光电门、实验主机、游标卡尺、米尺、天平、圆环、圆盘及两个相同圆柱体。
#section[实验内容]
调平上下盘并调整三条悬线，使挡光螺钉能触发光电门。静止后轻转上盘带动下盘纯扭转，摆角小于 5°。按实际累计周期数计时，依次测空盘、加圆环、加两圆柱和加圆盘，物体应居中或对称放置。分别多次测量几何尺寸，避免上下盘相对高度变化。
#section[数据记录与处理]
重力加速度 #f("gravity_ms2") m/s²。所有原始尺寸输入 cm、质量输入 g，惯量内部统一为 kg·m²。
#report-table(size:8*tpt,inset:3*tpt,header:([悬盘直径/cm],[垂直间距H/cm],[下悬点边长a/cm],[上悬点边长b/cm]),rows:range(1,count("lower_side_cm")+1).map(i=>(reading("suspension_diameter_cm",i),reading("vertical_height_cm",i),reading("lower_side_cm",i),reading("upper_side_cm",i))))
各尺寸取均值后，R=#result("lower_radius_cm") cm、r=#result("upper_radius_cm") cm。
#report-table(size:8*tpt,inset:3*tpt,header:([环内径/cm],[环外径/cm],[圆盘直径/cm],[小柱直径/cm],[槽直径/cm]),rows:range(1,count("ring_inner_cm")+1).map(i=>(reading("ring_inner_cm",i),reading("ring_outer_cm",i),reading("disk_diameter_cm",i),reading("cylinder_diameter_cm",i),reading("groove_diameter_cm",i))))
圆柱质心偏移 d=#result("cylinder_offset_cm") cm。
#for (key,title) in (("empty","空悬盘"),("ring","加圆环"),("pair","加两圆柱"),("disk","加圆盘")) {
 subsection(text(title))
 [待测物质量（空盘项为悬盘，圆柱项为两柱总质量）#f("mass_"+key+"_g") g，累计周期数 #f("cycles_"+key)。]
 report-table(header:([次数],[累计时长/s],[换算单周期/s]),rows:range(1,count("time_"+key)+1).map(i=>([#i],reading("time_"+key,i),reading("period_"+key,i))))
 [平均单周期 #result("period_"+key+"_mean") s；当前配置总惯量 #result("total_inertia_"+key) kg·m²。]
 parbreak()
}
#report-table(size:8*tpt,inset:3*tpt,header:([物体],[实测惯量/(kg·m²)],[计时贡献u],[理论惯量/(kg·m²)],[百分差/%]),rows:(("empty","悬盘"),("ring","圆环"),("pair","两柱组合"),("disk","圆盘")).map(((key,title))=>(text(title),result("inertia_"+key),result("inertia_"+key+"_u"),result("theory_"+key),result("inertia_"+key+"_error_percent"))))
#section[讨论与分析]
计时均值标准不确定度按重复测量计算；总惯量对周期的灵敏度为 $2g R r M T/(4pi^2 H)$。扣盘后的计时不确定度将载物与空盘两项平方合成，假定这两组计时独立。没有计入质量、悬点边长、高度和尺寸误差，也没有把加载后悬线伸长自动修正，因此这不是完整合成不确定度。

请比较圆环与圆盘质量和惯量，分析质量分布的影响；讨论摆角、盘不平行、悬线长度不等、杂散摇摆、居中误差，以及如何测量任意形状刚体。平行轴比较使用两圆柱的理论质心惯量加平移项，不用实测值反推理论值。
#reflection()
#section[实验结论]
悬盘、圆环、圆盘实测惯量分别为 #result("inertia_empty")、#result("inertia_ring")、#result("inertia_disk") kg·m²；两柱组合实测 #result("inertia_pair")、理论 #result("theory_pair") kg·m²，百分差 #result("inertia_pair_error_percent")%。应结合实际摆动与误差预算评价是否支持平行轴定理。
#records()

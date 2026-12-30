#!/bin/sh
# 100, 10000 aur 100000 records wali files
for n in 100 10000 100000; do
	awk -v n=$n 'BEGIN{print "first_num,second_num,op"; split("+ - * /",o," "); for(i=0;i<n;i++) print i "," i%10 "," o[i%4+1]}' > test_$n.csv
done

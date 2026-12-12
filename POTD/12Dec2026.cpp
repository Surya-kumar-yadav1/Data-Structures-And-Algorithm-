class Solution {
public:
    long long maxProduct(vector<int>& nums) {
        int n=nums.size();
        int max1=0,max2=0;
        int ind=-1;
        for(int i=0;i<n;i++){
            if(abs(nums[i])>abs(max1)){
                ind=i;
                max1=nums[i];
            }
        }
        for(int i=0;i<n;i++){
            if(i!=ind && abs(nums[i])>abs(max2)){max2=nums[i];}
        }
        if(max1==0 || max2==0) return 0;
        return (abs(max1)*1LL)*abs(max2)*(1e5*1LL);
    }
};

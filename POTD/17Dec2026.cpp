class Solution {
public:
    int longestArithmetic(vector<int>& nums) {
        int n=nums.size();
        int res=2;
        int len=2;
        for(int i=2;i<n;i++){
            if(nums[i]-nums[i-1]==nums[i-1]-nums[i-2]){
                len++;
            }
            else{
                len=2;
            }
            res=max(res,min(len+1,n));
        }
        for(int i=1;i<n-1;i++){
            int gap=nums[i+1]-nums[i-1];
            if(gap%2!=0) continue;
            int d=gap/2;
            if(nums[i-1]+d==nums[i]) continue;
            int left=1,right=1;
            for(int j=i-1;j>0 && nums[j-1]+d==nums[j];j--){left++;}
            for(int j=i+1;j<n-1 && nums[j]+d==nums[j+1];j++) {right++;}
            res=max(res,left+1+right);
        }
        return res;
    }
};

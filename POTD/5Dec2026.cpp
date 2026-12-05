//3561. Resulting String After Adjacent Removals
//Time Complexity: O(N)
//Space Complexity:O(N)
class Solution {
public:
    string resultingString(string s) {
        string ans="";
        for(char c:s){
            if(ans.empty()){
                ans.push_back(c);
                continue;
            }
            int val1=(ans.back()-'a'),val2=c-'a';
            bool cond1=(val1+1)%26==val2;
            bool cond2=(val1==(val2+1)%26);
            int val=ans.size();
            if(!ans.empty() && (cond1 || cond2)) {ans.pop_back();}
            else if(cond1==false && cond2==false) {ans.push_back(c);}
        }
        return ans;
    }
};
